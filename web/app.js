(() => {
  "use strict";

  const $ = (selector) => document.querySelector(selector);
  const canvas = $("#scene");
  const DEG = Math.PI / 180;
  const FOG = [0.035, 0.084, 0.073];
  const params = new URLSearchParams(window.location.search);
  const numberParam = (name, fallback) => {
    const raw = params.get(name);
    if (raw === null || raw === "") {
      return fallback;
    }
    const value = Number(raw);
    return Number.isFinite(value) ? value : fallback;
  };
  const requestedLOD = params.get("lod");

  const state = {
    city: null,
    auto: requestedLOD === null || requestedLOD === "auto",
    manualTier: ["0", "1", "2"].includes(requestedLOD) ? Number(requestedLOD) : 2,
    blockTiers: new Map(),
    counts: [0, 0, 0],
    camera: {
      yaw: numberParam("yaw", -0.62),
      pitch: Math.max(8, Math.min(78, numberParam("pitch", 36))) * DEG,
      distance: Math.max(62, Math.min(380, numberParam("distance", 304))),
      targetX: numberParam("x", 0),
      targetY: numberParam("y", 30),
      targetZ: numberParam("z", 0),
    },
    orbit: null,
    meshSignature: "",
    cameraMoving: false,
    focus: null,
    lastTime: 0,
  };

  const temp = {
    view: new Float32Array(16),
    proj: new Float32Array(16),
    viewProj: new Float32Array(16),
    eye: [0, 0, 0],
  };

  const palette = {
    body: [
      "#536e67", "#5b756f", "#4e6964", "#647a73", "#586f6b", "#6b7f78",
    ],
    glass: ["#456a69", "#4d7370", "#547976", "#3f6465"],
    roof: ["#334943", "#3a5049", "#2f4641", "#40554d"],
    detail: ["#789087", "#829a91", "#6d867e"],
    anomaly: "#bd572d",
    ground: "#10201c",
    pad: "#162720",
    plaza: "#1b2f27",
    park: "#14291f",
    line: "#527c6d",
    anomalyLine: "#ff8b55",
  };

  function hex(value) {
    const n = parseInt(value.slice(1), 16);
    return [((n >> 16) & 255) / 255, ((n >> 8) & 255) / 255, (n & 255) / 255];
  }

  function shade(color, amount) {
    return color.map((v) => Math.max(0, Math.min(1, v * amount)));
  }

  function mix(a, b, t) {
    return a.map((v, i) => v + (b[i] - v) * t);
  }

  function hash(value) {
    let h = 2166136261;
    for (let i = 0; i < value.length; i += 1) {
      h ^= value.charCodeAt(i);
      h = Math.imul(h, 16777619);
    }
    return (h >>> 0) / 4294967295;
  }

  function norm(v) {
    const length = Math.hypot(v[0], v[1], v[2]) || 1;
    return [v[0] / length, v[1] / length, v[2] / length];
  }

  function sub(a, b) {
    return [a[0] - b[0], a[1] - b[1], a[2] - b[2]];
  }

  function cross(a, b) {
    return [
      a[1] * b[2] - a[2] * b[1],
      a[2] * b[0] - a[0] * b[2],
      a[0] * b[1] - a[1] * b[0],
    ];
  }

  function dot(a, b) {
    return a[0] * b[0] + a[1] * b[1] + a[2] * b[2];
  }

  function faceNormal(a, b, c) {
    return norm(cross(sub(b, a), sub(c, a)));
  }

  function perspective(fov, aspect, near, far) {
    const f = 1 / Math.tan(fov / 2);
    const out = new Float32Array(16);
    out[0] = f / aspect;
    out[5] = f;
    out[10] = (far + near) / (near - far);
    out[11] = -1;
    out[14] = (2 * far * near) / (near - far);
    return out;
  }

  function lookAt(eye, center, up) {
    const z = norm(sub(eye, center));
    const x = norm(cross(up, z));
    const y = cross(z, x);
    return new Float32Array([
      x[0], y[0], z[0], 0,
      x[1], y[1], z[1], 0,
      x[2], y[2], z[2], 0,
      -dot(x, eye), -dot(y, eye), -dot(z, eye), 1,
    ]);
  }

  function multiply(a, b) {
    const out = new Float32Array(16);
    for (let col = 0; col < 4; col += 1) {
      for (let row = 0; row < 4; row += 1) {
        let value = 0;
        for (let k = 0; k < 4; k += 1) {
          value += a[k * 4 + row] * b[col * 4 + k];
        }
        out[col * 4 + row] = value;
      }
    }
    return out;
  }

  function cameraPosition(camera) {
    const horizontal = Math.cos(camera.pitch) * camera.distance;
    return [
      camera.targetX + Math.sin(camera.yaw) * horizontal,
      camera.targetY + Math.sin(camera.pitch) * camera.distance,
      camera.targetZ + Math.cos(camera.yaw) * horizontal,
    ];
  }

  const vertexShader = `
    precision highp float;
    attribute vec3 a_position;
    attribute vec3 a_normal;
    attribute vec3 a_color;
    attribute vec2 a_meta;
    uniform mat4 u_viewProj;
    varying vec3 vWorld;
    varying vec3 vNormal;
    varying vec3 vColor;
    varying vec2 vMeta;

    void main() {
      vWorld = a_position;
      vNormal = a_normal;
      vColor = a_color;
      vMeta = a_meta;
      gl_Position = u_viewProj * vec4(a_position, 1.0);
    }
  `;

  const fragmentShader = `
    precision highp float;
    varying vec3 vWorld;
    varying vec3 vNormal;
    varying vec3 vColor;
    varying vec2 vMeta;
    uniform vec3 u_eye;
    uniform vec3 u_fog;
    uniform float u_time;

    float hash21(vec2 p) {
      p = fract(p * vec2(123.34, 456.21));
      p += dot(p, p + 45.32);
      return fract(p.x * p.y);
    }

    void main() {
      vec3 n = normalize(vNormal);
      vec3 viewDir = normalize(u_eye - vWorld);
      if (dot(n, viewDir) < 0.0) n = -n;

      vec3 sunlight = normalize(vec3(-0.52, 0.84, 0.35));
      float diffuse = max(dot(n, sunlight), 0.0);
      float sky = n.y * 0.5 + 0.5;
      float tier = vMeta.x;
      float anomaly = vMeta.y;
      vec3 base = vColor;

      if (abs(n.y) < 0.45) {
        float axis = abs(n.x) > abs(n.z) ? vWorld.z : vWorld.x;
        float windowX = fract(axis / 3.15);
        float windowY = fract((vWorld.y + 0.7) / 3.45);
        float mx = smoothstep(0.18, 0.23, windowX) * (1.0 - smoothstep(0.76, 0.81, windowX));
        float my = smoothstep(0.20, 0.27, windowY) * (1.0 - smoothstep(0.71, 0.78, windowY));
        float window = mx * my;
        float grid = tier > 1.5 ? 1.0 : (tier > 0.5 ? 0.58 : 0.0);
        float lit = step(0.86, hash21(floor(vec2(axis / 3.15, vWorld.y / 3.45))));
        vec3 glazing = vec3(0.025, 0.075, 0.073) + lit * vec3(0.20, 0.15, 0.065);
        base = mix(base, glazing, window * grid * 0.84);
      }

      base = mix(base, vec3(0.76, 0.25, 0.075), anomaly * 0.72);
      vec3 ambient = mix(vec3(0.105, 0.155, 0.145), vec3(0.29, 0.375, 0.35), sky);
      vec3 direct = vec3(1.20, 1.08, 0.86) * diffuse * 0.86;
      float ao = mix(0.50, 1.0, smoothstep(0.0, 8.0, vWorld.y));
      vec3 color = base * (ambient + direct) * ao;
      color += anomaly * (0.12 + 0.035 * sin(u_time * 2.2)) * vec3(1.0, 0.30, 0.07);

      float distanceToEye = length(vWorld - u_eye);
      float fog = smoothstep(120.0, 430.0, distanceToEye);
      color = mix(color, u_fog, fog * 0.92);
      gl_FragColor = vec4(color, 1.0);
    }
  `;

  const lineVertexShader = `
    precision highp float;
    attribute vec3 a_position;
    attribute vec3 a_color;
    uniform mat4 u_viewProj;
    varying vec3 vColor;
    void main() {
      vColor = a_color;
      gl_Position = u_viewProj * vec4(a_position, 1.0);
    }
  `;

  const lineFragmentShader = `
    precision highp float;
    varying vec3 vColor;
    void main() {
      gl_FragColor = vec4(vColor, 1.0);
    }
  `;

  let gl = null;
  let scene = null;

  function compile(type, source) {
    const shader = gl.createShader(type);
    gl.shaderSource(shader, source);
    gl.compileShader(shader);
    if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS)) {
      throw new Error(gl.getShaderInfoLog(shader) || "Shader compilation failed");
    }
    return shader;
  }

  function program(vertex, fragment) {
    const result = gl.createProgram();
    gl.attachShader(result, compile(gl.VERTEX_SHADER, vertex));
    gl.attachShader(result, compile(gl.FRAGMENT_SHADER, fragment));
    gl.linkProgram(result);
    if (!gl.getProgramParameter(result, gl.LINK_STATUS)) {
      throw new Error(gl.getProgramInfoLog(result) || "Program link failed");
    }
    return result;
  }

  function createScene() {
    const solid = program(vertexShader, fragmentShader);
    const lines = program(lineVertexShader, lineFragmentShader);
    gl.useProgram(solid);
    return {
      solid,
      lines,
      solidLocations: {
        position: gl.getAttribLocation(solid, "a_position"),
        normal: gl.getAttribLocation(solid, "a_normal"),
        color: gl.getAttribLocation(solid, "a_color"),
        meta: gl.getAttribLocation(solid, "a_meta"),
        viewProj: gl.getUniformLocation(solid, "u_viewProj"),
        eye: gl.getUniformLocation(solid, "u_eye"),
        fog: gl.getUniformLocation(solid, "u_fog"),
        time: gl.getUniformLocation(solid, "u_time"),
      },
      lineLocations: {
        position: gl.getAttribLocation(lines, "a_position"),
        color: gl.getAttribLocation(lines, "a_color"),
        viewProj: gl.getUniformLocation(lines, "u_viewProj"),
      },
      buffers: {
        solid: gl.createBuffer(),
        lines: gl.createBuffer(),
      },
      counts: { solid: 0, lines: 0 },
    };
  }

  class MeshBuilder {
    constructor() {
      this.solid = [];
      this.lines = [];
    }

    vertex(position, normal, color, tier, anomaly) {
      this.solid.push(
        position[0], position[1], position[2],
        normal[0], normal[1], normal[2],
        color[0], color[1], color[2],
        tier, anomaly,
      );
    }

    triangle(a, b, c, normal, color, tier = 0, anomaly = 0) {
      this.vertex(a, normal, color, tier, anomaly);
      this.vertex(b, normal, color, tier, anomaly);
      this.vertex(c, normal, color, tier, anomaly);
    }

    quad(a, b, c, d, normal, color, tier = 0, anomaly = 0) {
      this.triangle(a, b, c, normal, color, tier, anomaly);
      this.triangle(a, c, d, normal, color, tier, anomaly);
    }

    autoQuad(a, b, c, d, color, tier = 0, anomaly = 0) {
      this.quad(a, b, c, d, faceNormal(a, b, c), color, tier, anomaly);
    }

    line(a, b, color) {
      this.lines.push(
        a[0], a[1], a[2], color[0], color[1], color[2],
        b[0], b[1], b[2], color[0], color[1], color[2],
      );
    }

    solidData() {
      return new Float32Array(this.solid);
    }

    lineData() {
      return new Float32Array(this.lines);
    }
  }

  function bounds(points) {
    let minX = Infinity;
    let maxX = -Infinity;
    let minZ = Infinity;
    let maxZ = -Infinity;
    for (const point of points) {
      minX = Math.min(minX, point.x);
      maxX = Math.max(maxX, point.x);
      minZ = Math.min(minZ, point.z);
      maxZ = Math.max(maxZ, point.z);
    }
    return { minX, maxX, minZ, maxZ };
  }

  function pushBox(builder, box, color, tier, anomaly = 0) {
    const x0 = box.x0;
    const x1 = box.x1;
    const z0 = box.z0;
    const z1 = box.z1;
    const y0 = box.y0;
    const y1 = box.y1;
    const sides = [
      [[x0, y0, z0], [x1, y0, z0], [x1, y1, z0], [x0, y1, z0], [0, 0, -1]],
      [[x1, y0, z0], [x1, y0, z1], [x1, y1, z1], [x1, y1, z0], [1, 0, 0]],
      [[x1, y0, z1], [x0, y0, z1], [x0, y1, z1], [x1, y1, z1], [0, 0, 1]],
      [[x0, y0, z1], [x0, y0, z0], [x0, y1, z0], [x0, y1, z1], [-1, 0, 0]],
    ];
    for (const [a, b, c, d, normal] of sides) {
      builder.quad(a, b, c, d, normal, shade(color, 0.92), tier, anomaly);
    }
    builder.quad(
      [x0, y1, z0], [x1, y1, z0], [x1, y1, z1], [x0, y1, z1],
      [0, 1, 0], color, tier, anomaly,
    );
  }

  function makeRenderer() {
    gl = canvas.getContext("webgl", {
      alpha: true,
      antialias: true,
      premultipliedAlpha: false,
      powerPreference: "high-performance",
    });
    if (!gl) {
      $("#webglWarning").hidden = false;
      return false;
    }
    scene = createScene();
    gl.enable(gl.DEPTH_TEST);
    gl.depthFunc(gl.LEQUAL);
    gl.disable(gl.CULL_FACE);
    gl.clearColor(0, 0, 0, 0);
    return true;
  }

  function addCircle(builder, cx, cz, radius, y, color, segments = 48) {
    for (let i = 0; i < segments; i += 1) {
      const a0 = (i / segments) * Math.PI * 2;
      const a1 = ((i + 1) / segments) * Math.PI * 2;
      builder.line(
        [cx + Math.cos(a0) * radius, y, cz + Math.sin(a0) * radius],
        [cx + Math.cos(a1) * radius, y, cz + Math.sin(a1) * radius],
        color,
      );
    }
  }

  function addGround(builder, city) {
    const ground = hex(palette.ground);
    const extent = 720;
    builder.quad(
      [-extent, -0.35, -extent], [extent, -0.35, -extent],
      [extent, -0.35, extent], [-extent, -0.35, extent],
      [0, 1, 0], ground, 0, 0,
    );

    const pad = hex(palette.pad);
    const park = hex(palette.park);
    const plaza = hex(palette.plaza);
    const blockLine = hex(palette.line);
    for (const block of city.blocks) {
      const h = block.size / 2;
      const x0 = block.center.x - h;
      const x1 = block.center.x + h;
      const z0 = block.center.z - h;
      const z1 = block.center.z + h;
      const color = block.kind === "park" ? park : block.kind === "plaza" ? plaza : pad;
      builder.quad(
        [x0, 0.015, z0], [x1, 0.015, z0],
        [x1, 0.015, z1], [x0, 0.015, z1],
        [0, 1, 0], color, 0, 0,
      );
      const edge = shade(color, 1.16);
      builder.line([x0, 0.06, z0], [x1, 0.06, z0], edge);
      builder.line([x1, 0.06, z0], [x1, 0.06, z1], edge);
      builder.line([x1, 0.06, z1], [x0, 0.06, z1], edge);
      builder.line([x0, 0.06, z1], [x0, 0.06, z0], edge);
    }

    const streetLine = [0.105, 0.18, 0.155];
    const cityEdge = (city.columnCount * city.blockPitch) / 2;
    for (let row = 0; row < city.rowCount - 1; row += 1) {
      const z = (row - (city.rowCount - 1) / 2) * city.blockPitch + city.blockPitch / 2;
      for (let x = -cityEdge; x < cityEdge; x += 12) {
        builder.line([x, 0.035, z], [x + 5.2, 0.035, z], streetLine);
      }
    }
    for (let col = 0; col < city.columnCount - 1; col += 1) {
      const x = (col - (city.columnCount - 1) / 2) * city.blockPitch + city.blockPitch / 2;
      for (let z = -cityEdge; z < cityEdge; z += 12) {
        builder.line([x, 0.035, z], [x, 0.035, z + 5.2], streetLine);
      }
    }

    const plazaBlock = city.blocks.find((block) => block.kind === "plaza");
    if (plazaBlock) {
      addCircle(builder, plazaBlock.center.x, plazaBlock.center.z, 8.4, 0.07, shade(blockLine, 1.3), 64);
      addCircle(builder, plazaBlock.center.x, plazaBlock.center.z, 5.2, 0.07, shade(blockLine, 1.1), 64);
    }
  }

  function addPolygonCap(builder, points, y, color, tier, anomaly) {
    for (let i = 1; i < points.length - 1; i += 1) {
      builder.triangle(
        [points[0].x, y, points[0].z],
        [points[i].x, y, points[i].z],
        [points[i + 1].x, y, points[i + 1].z],
        [0, 1, 0], color, tier, anomaly,
      );
    }
  }

  function addWallPrism(builder, points, height, color, tier, anomaly) {
    for (let i = 0; i < points.length; i += 1) {
      const a = points[i];
      const b = points[(i + 1) % points.length];
      const normal = norm([b.z - a.z, 0, -(b.x - a.x)]);
      builder.quad(
        [a.x, 0.08, a.z], [b.x, 0.08, b.z],
        [b.x, height, b.z], [a.x, height, a.z],
        normal, color, tier, anomaly,
      );
    }
  }

  function addParapet(builder, box, height, color, tier, anomaly) {
    const lip = height + 0.75;
    const inset = 0.28;
    const thickness = 0.55;
    pushBox(builder, {
      x0: box.minX + inset, x1: box.maxX - inset,
      z0: box.minZ + inset, z1: box.minZ + inset + thickness,
      y0: height, y1: lip,
    }, color, tier, anomaly);
    pushBox(builder, {
      x0: box.minX + inset, x1: box.maxX - inset,
      z0: box.maxZ - inset - thickness, z1: box.maxZ - inset,
      y0: height, y1: lip,
    }, color, tier, anomaly);
    pushBox(builder, {
      x0: box.minX + inset, x1: box.minX + inset + thickness,
      z0: box.minZ + inset + thickness, z1: box.maxZ - inset - thickness,
      y0: height, y1: lip,
    }, color, tier, anomaly);
    pushBox(builder, {
      x0: box.maxX - inset - thickness, x1: box.maxX - inset,
      z0: box.minZ + inset + thickness, z1: box.maxZ - inset - thickness,
      y0: height, y1: lip,
    }, color, tier, anomaly);
  }

  function addGableRoof(builder, box, height, color, tier, anomaly) {
    const width = box.maxX - box.minX;
    const depth = box.maxZ - box.minZ;
    const overhang = 0.45;
    const minX = box.minX - overhang;
    const maxX = box.maxX + overhang;
    const minZ = box.minZ - overhang;
    const maxZ = box.maxZ + overhang;
    const cx = (minX + maxX) / 2;
    const cz = (minZ + maxZ) / 2;
    const rise = Math.min(4.8, Math.min(width, depth) * 0.24);
    const alongX = width >= depth;
    const roof = shade(color, 0.87);
    if (alongX) {
      const a = [minX, height, minZ];
      const b = [maxX, height, minZ];
      const c = [maxX, height, maxZ];
      const d = [minX, height, maxZ];
      const r0 = [minX, height + rise, cz];
      const r1 = [maxX, height + rise, cz];
      builder.autoQuad(a, b, r1, r0, roof, tier, anomaly);
      builder.autoQuad(d, c, r1, r0, roof, tier, anomaly);
      builder.triangle(a, d, r0, [0, 0, 1], shade(color, 0.8), tier, anomaly);
      builder.triangle(b, c, r1, [0, 0, -1], shade(color, 0.8), tier, anomaly);
    } else {
      const a = [minX, height, minZ];
      const b = [maxX, height, minZ];
      const c = [maxX, height, maxZ];
      const d = [minX, height, maxZ];
      const r0 = [cx, height + rise, minZ];
      const r1 = [cx, height + rise, maxZ];
      builder.autoQuad(a, d, r1, r0, roof, tier, anomaly);
      builder.autoQuad(b, r0, r1, c, roof, tier, anomaly);
      builder.triangle(a, r0, b, [-1, 0, 0], shade(color, 0.8), tier, anomaly);
      builder.triangle(d, r1, c, [1, 0, 0], shade(color, 0.8), tier, anomaly);
    }
    builder.line([minX, height + 0.03, minZ], [maxX, height + 0.03, minZ], shade(roof, 1.22));
    builder.line([minX, height + 0.03, maxZ], [maxX, height + 0.03, maxZ], shade(roof, 1.22));
    if (alongX) {
      builder.line([minX, height + rise + 0.03, cz], [maxX, height + rise + 0.03, cz], shade(roof, 1.35));
    } else {
      builder.line([cx, height + rise + 0.03, minZ], [cx, height + rise + 0.03, maxZ], shade(roof, 1.35));
    }
  }

  function addHipRoof(builder, box, height, color, tier, anomaly) {
    const overhang = 0.5;
    const minX = box.minX - overhang;
    const maxX = box.maxX + overhang;
    const minZ = box.minZ - overhang;
    const maxZ = box.maxZ + overhang;
    const cx = (minX + maxX) / 2;
    const cz = (minZ + maxZ) / 2;
    const width = maxX - minX;
    const depth = maxZ - minZ;
    const rise = Math.min(5.6, Math.min(width, depth) * 0.29);
    const roof = shade(color, 0.82);
    const a = [minX, height, minZ];
    const b = [maxX, height, minZ];
    const c = [maxX, height, maxZ];
    const d = [minX, height, maxZ];
    let r0;
    let r1;
    if (width >= depth) {
      const half = Math.max(0.8, (width - depth) / 2);
      r0 = [cx - half, height + rise, cz];
      r1 = [cx + half, height + rise, cz];
    } else {
      const half = Math.max(0.8, (depth - width) / 2);
      r0 = [cx, height + rise, cz - half];
      r1 = [cx, height + rise, cz + half];
    }
    if (width >= depth) {
      builder.autoQuad(a, b, r1, r0, roof, tier, anomaly);
      builder.autoQuad(d, r0, r1, c, roof, tier, anomaly);
      builder.triangle(a, d, r0, [-1, 0, 0], shade(color, 0.73), tier, anomaly);
      builder.triangle(b, r1, c, [1, 0, 0], shade(color, 0.73), tier, anomaly);
    } else {
      builder.autoQuad(a, d, r1, r0, roof, tier, anomaly);
      builder.autoQuad(b, r0, r1, c, roof, tier, anomaly);
      builder.triangle(a, r0, b, [0, 0, -1], shade(color, 0.73), tier, anomaly);
      builder.triangle(d, r1, c, [0, 0, 1], shade(color, 0.73), tier, anomaly);
    }
    builder.line(r0, r1, shade(roof, 1.4));
  }

  function addRoofPlant(builder, box, height, color, tier, anomaly, seed, tall) {
    const w = box.maxX - box.minX;
    const d = box.maxZ - box.minZ;
    const cx = (box.minX + box.maxX) / 2;
    const cz = (box.minZ + box.maxZ) / 2;
    const unitColor = shade(color, 1.12);
    const count = tier >= 2 ? 2 : 1;
    for (let i = 0; i < count; i += 1) {
      const offset = (i - (count - 1) / 2) * Math.min(3.4, w * 0.27);
      const unitW = Math.min(3.2, w * (0.16 + seed * 0.08));
      const unitD = Math.min(2.8, d * (0.15 + ((seed * 7) % 1) * 0.08));
      pushBox(builder, {
        x0: cx + offset - unitW / 2, x1: cx + offset + unitW / 2,
        z0: cz + d * 0.04 - unitD / 2, z1: cz + d * 0.04 + unitD / 2,
        y0: height, y1: height + 1.1 + seed * 1.25,
      }, unitColor, tier, anomaly);
    }
    if (tier >= 2) {
      const stairW = Math.min(3.6, w * 0.24);
      const stairD = Math.min(3.1, d * 0.22);
      pushBox(builder, {
        x0: box.minX + w * 0.11, x1: box.minX + w * 0.11 + stairW,
        z0: box.maxZ - d * 0.13 - stairD, z1: box.maxZ - d * 0.13,
        y0: height, y1: height + 2.65,
      }, shade(color, 1.22), tier, anomaly);
      if (tall) {
        const mastX = cx + w * 0.17;
        const mastZ = cz - d * 0.12;
        const mastTop = height + 10 + seed * 7;
        pushBox(builder, {
          x0: mastX - 0.12, x1: mastX + 0.12,
          z0: mastZ - 0.12, z1: mastZ + 0.12,
          y0: height + 2.6, y1: mastTop,
        }, shade(color, 1.45), tier, anomaly);
        builder.line([mastX, mastTop, mastZ], [mastX, mastTop + 1.7, mastZ], shade(unitColor, 1.55));
      }
    }
  }

  function addBuilding(builder, building, tier) {
    const points = building.footprint;
    const box = bounds(points);
    const anomaly = building.anomaly ? 1 : 0;
    const seed = hash(building.id);
    let color;
    if (building.anomaly) {
      color = hex(palette.anomaly);
    } else if (building.height > 48) {
      color = hex(palette.glass[Math.floor(seed * palette.glass.length)]);
    } else {
      color = hex(palette.body[Math.floor(seed * palette.body.length)]);
    }
    const height = building.height;
    const bodyColor = tier === 0 ? shade(color, 0.92) : color;
    addWallPrism(builder, points, height, bodyColor, tier, anomaly);

    if (tier === 0) {
      addPolygonCap(builder, points, height + 0.02, shade(color, 0.72), tier, anomaly);
    } else if (building.style === "gable") {
      addPolygonCap(builder, points, height + 0.01, shade(color, 0.7), tier, anomaly);
      addGableRoof(builder, box, height + 0.02, hex(palette.roof[Math.floor(seed * palette.roof.length)]), tier, anomaly);
      if (tier >= 2) {
        const chimneyW = Math.min(1.8, (box.maxX - box.minX) * 0.2);
        pushBox(builder, {
          x0: box.minX + (box.maxX - box.minX) * 0.18,
          x1: box.minX + (box.maxX - box.minX) * 0.18 + chimneyW,
          z0: box.maxZ - (box.maxZ - box.minZ) * 0.24,
          z1: box.maxZ - (box.maxZ - box.minZ) * 0.24 + 1.4,
          y0: height + 0.2, y1: height + 3.4,
        }, shade(color, 1.18), tier, anomaly);
      }
    } else if (building.style === "hip") {
      addPolygonCap(builder, points, height + 0.01, shade(color, 0.7), tier, anomaly);
      addHipRoof(builder, box, height + 0.02, hex(palette.roof[Math.floor(seed * palette.roof.length)]), tier, anomaly);
      if (tier >= 2) {
        const mastX = (box.minX + box.maxX) / 2 + (seed - 0.5) * 2.2;
        const mastZ = (box.minZ + box.maxZ) / 2;
        const top = height + 7 + seed * 5;
        pushBox(builder, {
          x0: mastX - 0.09, x1: mastX + 0.09,
          z0: mastZ - 0.09, z1: mastZ + 0.09,
          y0: height + 3.2, y1: top,
        }, shade(color, 1.35), tier, anomaly);
      }
    } else {
      addPolygonCap(builder, points, height + 0.02, shade(color, 0.68), tier, anomaly);
      addParapet(builder, box, height, shade(color, 0.9), tier, anomaly);
      addRoofPlant(builder, box, height + 0.15, color, tier, anomaly, seed, height > 56);
    }

    if (tier >= 1) {
      for (let i = 0; i < points.length; i += 1) {
        const a = points[i];
        const b = points[(i + 1) % points.length];
        builder.line([a.x, height + 0.035, a.z], [b.x, height + 0.035, b.z], shade(color, 1.3));
      }
    }
    const baseColor = building.anomaly ? hex(palette.anomalyLine) : shade(hex(palette.line), 0.78);
    for (let i = 0; i < points.length; i += 1) {
      const a = points[i];
      const b = points[(i + 1) % points.length];
      builder.line([a.x, 0.16, a.z], [b.x, 0.16, b.z], baseColor);
    }
    if (tier >= 2 && building.height > 28) {
      const detailColor = shade(hex(palette.detail[Math.floor(seed * palette.detail.length)]), 1.15);
      for (let y = 5; y < height - 3; y += 11.2) {
        for (let i = 0; i < points.length; i += 1) {
          const a = points[i];
          const b = points[(i + 1) % points.length];
          const inward = 0.08;
          const n = norm([b.z - a.z, 0, -(b.x - a.x)]);
          builder.line(
            [a.x + n[0] * inward, y, a.z + n[2] * inward],
            [b.x + n[0] * inward, y, b.z + n[2] * inward],
            detailColor,
          );
        }
      }
    }
  }

  function tierForBlock(block, previous) {
    const camera = cameraPosition(state.camera);
    const dx = block.center.x - camera[0];
    const dz = block.center.z - camera[2];
    const ratio = Math.hypot(dx, dz) / state.camera.distance;
    const policy = state.city.lodPolicy;
    let natural;
    if (ratio <= policy.highRatio) {
      natural = 2;
    } else if (ratio <= policy.mediumRatio) {
      natural = 1;
    } else {
      natural = 0;
    }
    if (previous === undefined || previous === natural) {
      return natural;
    }
    if (previous === 2 && ratio <= policy.highRatio + policy.hysteresis) {
      return 2;
    }
    if (previous === 1 &&
        ratio >= policy.highRatio - policy.hysteresis &&
        ratio <= policy.mediumRatio + policy.hysteresis) {
      return 1;
    }
    if (previous === 0 && ratio >= policy.mediumRatio - policy.hysteresis) {
      return 0;
    }
    return natural;
  }

  function computeTiers() {
    if (!state.auto) {
      return new Map(state.city.blocks.map((block) => [block.id, state.manualTier]));
    }
    const next = new Map();
    for (const block of state.city.blocks) {
      next.set(block.id, tierForBlock(block, state.blockTiers.get(block.id)));
    }
    return next;
  }

  function tierSignature(tiers) {
    let signature = state.auto ? "A" : `M${state.manualTier}`;
    for (const block of state.city.blocks) {
      signature += String(tiers.get(block.id));
    }
    return signature;
  }

  function rebuildScene() {
    const tiers = computeTiers();
    const signature = tierSignature(tiers);
    if (signature === state.meshSignature) {
      return;
    }
    state.blockTiers = tiers;
    state.meshSignature = signature;
    const builder = new MeshBuilder();
    addGround(builder, state.city);
    const counts = [0, 0, 0];
    for (const building of state.city.buildings) {
      const tier = tiers.get(building.blockId) ?? 0;
      addBuilding(builder, building, tier);
      counts[tier] += 1;
    }
    uploadMesh(builder);
    state.counts = counts;
    updateLODReadout();
  }

  function uploadMesh(builder) {
    const solid = builder.solidData();
    const lines = builder.lineData();
    gl.bindBuffer(gl.ARRAY_BUFFER, scene.buffers.solid);
    gl.bufferData(gl.ARRAY_BUFFER, solid, gl.DYNAMIC_DRAW);
    gl.bindBuffer(gl.ARRAY_BUFFER, scene.buffers.lines);
    gl.bufferData(gl.ARRAY_BUFFER, lines, gl.DYNAMIC_DRAW);
    scene.counts.solid = solid.length / 11;
    scene.counts.lines = lines.length / 6;
  }

  function resizeCanvas() {
    const dpr = Math.min(window.devicePixelRatio || 1, 2);
    const width = Math.max(1, Math.floor(canvas.clientWidth * dpr));
    const height = Math.max(1, Math.floor(canvas.clientHeight * dpr));
    if (canvas.width !== width || canvas.height !== height) {
      canvas.width = width;
      canvas.height = height;
    }
  }

  function drawSolid() {
    const locations = scene.solidLocations;
    const stride = 11 * 4;
    gl.bindBuffer(gl.ARRAY_BUFFER, scene.buffers.solid);
    gl.enableVertexAttribArray(locations.position);
    gl.vertexAttribPointer(locations.position, 3, gl.FLOAT, false, stride, 0);
    gl.enableVertexAttribArray(locations.normal);
    gl.vertexAttribPointer(locations.normal, 3, gl.FLOAT, false, stride, 3 * 4);
    gl.enableVertexAttribArray(locations.color);
    gl.vertexAttribPointer(locations.color, 3, gl.FLOAT, false, stride, 6 * 4);
    gl.enableVertexAttribArray(locations.meta);
    gl.vertexAttribPointer(locations.meta, 2, gl.FLOAT, false, stride, 9 * 4);
    gl.enable(gl.POLYGON_OFFSET_FILL);
    gl.polygonOffset(1.0, 1.0);
    gl.drawArrays(gl.TRIANGLES, 0, scene.counts.solid);
    gl.disable(gl.POLYGON_OFFSET_FILL);
  }

  function drawLines() {
    const locations = scene.lineLocations;
    const stride = 6 * 4;
    gl.bindBuffer(gl.ARRAY_BUFFER, scene.buffers.lines);
    gl.enableVertexAttribArray(locations.position);
    gl.vertexAttribPointer(locations.position, 3, gl.FLOAT, false, stride, 0);
    gl.enableVertexAttribArray(locations.color);
    gl.vertexAttribPointer(locations.color, 3, gl.FLOAT, false, stride, 3 * 4);
    gl.drawArrays(gl.LINES, 0, scene.counts.lines);
  }

  function updateFocus(now) {
    if (!state.focus) {
      return;
    }
    const progress = Math.min(1, (now - state.focus.start) / state.focus.duration);
    const eased = progress * progress * (3 - 2 * progress);
    const from = state.focus.from;
    const to = state.focus.to;
    state.camera.targetX = from.targetX + (to.targetX - from.targetX) * eased;
    state.camera.targetY = from.targetY + (to.targetY - from.targetY) * eased;
    state.camera.targetZ = from.targetZ + (to.targetZ - from.targetZ) * eased;
    state.camera.distance = from.distance + (to.distance - from.distance) * eased;
    if (progress >= 1) {
      state.focus = null;
    }
  }

  function draw(now) {
    if (!gl || !state.city) {
      return;
    }
    updateFocus(now);
    resizeCanvas();
    rebuildScene();

    gl.viewport(0, 0, canvas.width, canvas.height);
    gl.clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT);
    gl.enable(gl.DEPTH_TEST);
    gl.depthFunc(gl.LEQUAL);
    gl.disable(gl.BLEND);

    const eye = cameraPosition(state.camera);
    temp.eye = eye;
    temp.proj = perspective(44 * DEG, canvas.width / canvas.height, 0.5, 1600);
    temp.view = lookAt(eye, [state.camera.targetX, state.camera.targetY, state.camera.targetZ], [0, 1, 0]);
    temp.viewProj = multiply(temp.proj, temp.view);

    gl.useProgram(scene.solid);
    gl.uniformMatrix4fv(scene.solidLocations.viewProj, false, temp.viewProj);
    gl.uniform3fv(scene.solidLocations.eye, eye);
    gl.uniform3fv(scene.solidLocations.fog, FOG);
    gl.uniform1f(scene.solidLocations.time, now * 0.001);
    drawSolid();

    gl.useProgram(scene.lines);
    gl.uniformMatrix4fv(scene.lineLocations.viewProj, false, temp.viewProj);
    drawLines();

    updateCameraReadout();
  }

  function loop(now) {
    draw(now);
    requestAnimationFrame(loop);
  }

  function formatMetres(value) {
    if (!Number.isFinite(value)) {
      return "—";
    }
    return `${Math.abs(value) >= 100 ? value.toFixed(0) : value.toFixed(1)}m`;
  }

  function updateLODReadout() {
    if (!state.city) {
      return;
    }
    const cards = document.querySelectorAll(".lod-card");
    cards.forEach((card) => {
      const tier = Number(card.dataset.lod);
      const count = state.counts[tier] || 0;
      card.querySelector(".lod-count").textContent = count.toLocaleString();
      card.classList.toggle("is-present", count > 0);
      const active = !state.auto && state.manualTier === tier;
      card.classList.toggle("is-active", active);
      card.setAttribute("aria-pressed", String(active));
    });
    const autoButton = $("#autoButton");
    autoButton.classList.toggle("is-active", state.auto);
    autoButton.setAttribute("aria-pressed", String(state.auto));
    $("#lodModeLabel").textContent = state.auto ? "DISTANCE ADAPTIVE" : `FORCED · ${["LOW", "MEDIUM", "HIGH"][state.manualTier]}`;
    const names = ["LOW", "MEDIUM", "HIGH"];
    $("#lodSummary").innerHTML = state.auto
      ? `LOD MIX <b>${state.counts[2]}H / ${state.counts[1]}M / ${state.counts[0]}L</b>`
      : `FORCED <b>${names[state.manualTier]} · ${state.counts[state.manualTier]}</b>`;
  }

  function renderStats() {
    const stats = state.city.stats;
    $("#rawMax").textContent = formatMetres(stats.rawMax);
    $("#cleanMax").textContent = formatMetres(stats.cleanedMax);
    $("#buildingCount").textContent = stats.buildings.toLocaleString();
    $("#anomalyCount").textContent = String(stats.anomalies).padStart(2, "0");
    const retained = stats.buildings > 0 ? ((stats.buildings - stats.dropped) / stats.buildings) * 100 : 100;
    $("#retainedCount").textContent = `${retained.toFixed(0)}%`;
  }

  function anomalyKind(anomaly) {
    if (!anomaly) {
      return "FLAG";
    }
    return anomaly.kind === "missing" ? "FALLBACK" : "CLAMPED";
  }

  function renderAnomalies() {
    const list = $("#anomalyList");
    list.replaceChildren();
    const anomalies = state.city.buildings.filter((building) => building.anomaly);
    if (anomalies.length === 0) {
      const empty = document.createElement("div");
      empty.className = "empty-row";
      empty.textContent = "No height anomalies detected.";
      list.append(empty);
      return;
    }
    for (const building of anomalies) {
      const row = document.createElement("button");
      row.type = "button";
      row.className = "anomaly-row";
      row.title = building.anomaly.reason;
      row.dataset.building = building.id;

      const dot = document.createElement("span");
      dot.className = "anomaly-dot";

      const id = document.createElement("span");
      id.className = "anomaly-id";
      id.textContent = building.id;

      const change = document.createElement("span");
      change.className = "anomaly-change";
      const raw = document.createElement("del");
      raw.textContent = formatMetres(building.rawHeight);
      const arrow = document.createElement("i");
      arrow.textContent = "→";
      const clean = document.createElement("b");
      clean.textContent = formatMetres(building.height);
      change.append(raw, arrow, clean);

      const kind = document.createElement("span");
      kind.className = "anomaly-kind";
      kind.textContent = anomalyKind(building.anomaly);
      row.append(dot, id, change, kind);
      list.append(row);
    }
  }

  function updateCameraReadout() {
    const azimuth = ((state.camera.yaw / DEG) % 360 + 360) % 360;
    const pitch = state.camera.pitch / DEG;
    $("#azimuthValue").textContent = `${String(Math.round(azimuth)).padStart(3, "0")}°`;
    $("#pitchValue").textContent = `${pitch.toFixed(1)}°`;
    $("#rangeValue").textContent = `${Math.round(state.camera.distance)}m`;
    $("#compass .needle").style.transform = `rotate(${azimuth}deg)`;
    const slider = $("#pitchSlider");
    if (document.activeElement !== slider) {
      slider.value = String(pitch);
    }
  }

  function showToast(message) {
    const toast = $("#focusToast");
    toast.textContent = message;
    toast.classList.add("is-visible");
    window.clearTimeout(showToast.timer);
    showToast.timer = window.setTimeout(() => toast.classList.remove("is-visible"), 2600);
  }

  function focusBuilding(building) {
    state.focus = {
      start: performance.now(),
      duration: 720,
      from: {
        targetX: state.camera.targetX,
        targetY: state.camera.targetY,
        targetZ: state.camera.targetZ,
        distance: state.camera.distance,
      },
      to: {
        targetX: building.center.x,
        targetY: Math.min(26, Math.max(8, building.height * 0.38)),
        targetZ: building.center.z,
        distance: Math.max(62, Math.min(126, 52 + building.height * 1.18)),
      },
    };
    const raw = formatMetres(building.rawHeight);
    const clean = formatMetres(building.height);
    showToast(`${building.id} · HEIGHT RETAINED ${raw} → ${clean}`);
  }

  function updateClock() {
    const now = new Date();
    $("#systemTime").textContent = now.toLocaleTimeString("en-GB", { hour12: false });
  }

  function bindControls() {
    const autoButton = $("#autoButton");
    autoButton.addEventListener("click", () => {
      state.auto = true;
      state.blockTiers.clear();
      state.focus = null;
      updateLODReadout();
    });

    document.querySelectorAll(".lod-card").forEach((card) => {
      card.addEventListener("click", () => {
        state.auto = false;
        state.manualTier = Number(card.dataset.lod);
        state.blockTiers.clear();
        state.focus = null;
        updateLODReadout();
      });
    });

    canvas.addEventListener("pointerdown", (event) => {
      if (event.button !== 0) {
        return;
      }
      canvas.setPointerCapture(event.pointerId);
      canvas.classList.add("is-dragging");
      state.focus = null;
      state.orbit = {
        x: event.clientX,
        y: event.clientY,
        yaw: state.camera.yaw,
        pitch: state.camera.pitch,
      };
    });
    canvas.addEventListener("pointermove", (event) => {
      if (!state.orbit) {
        return;
      }
      const dx = event.clientX - state.orbit.x;
      const dy = event.clientY - state.orbit.y;
      state.camera.yaw = state.orbit.yaw - dx * 0.0065;
      state.camera.pitch = Math.max(8 * DEG, Math.min(78 * DEG, state.orbit.pitch + dy * 0.0052));
    });
    const endOrbit = (event) => {
      if (!state.orbit) {
        return;
      }
      state.orbit = null;
      canvas.classList.remove("is-dragging");
      if (canvas.hasPointerCapture(event.pointerId)) {
        canvas.releasePointerCapture(event.pointerId);
      }
    };
    canvas.addEventListener("pointerup", endOrbit);
    canvas.addEventListener("pointercancel", endOrbit);
    canvas.addEventListener("wheel", (event) => {
      event.preventDefault();
      state.focus = null;
      state.camera.distance = Math.max(62, Math.min(380, state.camera.distance * Math.exp(event.deltaY * 0.0011)));
    }, { passive: false });

    $("#pitchSlider").addEventListener("input", (event) => {
      state.focus = null;
      state.camera.pitch = Number(event.target.value) * DEG;
    });

    $("#anomalyList").addEventListener("click", (event) => {
      const row = event.target.closest(".anomaly-row");
      if (!row) {
        return;
      }
      const building = state.city.buildings.find((item) => item.id === row.dataset.building);
      if (building) {
        focusBuilding(building);
      }
    });

    window.addEventListener("keydown", (event) => {
      if (event.target instanceof HTMLInputElement) {
        return;
      }
      if (event.key === "1" || event.key === "2" || event.key === "3") {
        state.auto = false;
        state.manualTier = Number(event.key) - 1;
        state.blockTiers.clear();
        state.focus = null;
        updateLODReadout();
      } else if (event.key.toLowerCase() === "a") {
        state.auto = true;
        state.blockTiers.clear();
        state.focus = null;
        updateLODReadout();
      } else if (event.key.toLowerCase() === "r") {
        resetCamera();
      }
    });
  }

  function resetCamera() {
    state.focus = null;
    state.camera.yaw = -0.62;
    state.camera.pitch = 36 * DEG;
    state.camera.distance = 304;
    state.camera.targetX = 0;
    state.camera.targetY = 30;
    state.camera.targetZ = 0;
    state.auto = true;
    state.blockTiers.clear();
    showToast("Camera reset · distance-adaptive LOD");
  }

  async function loadCity() {
    try {
      const response = await fetch("/api/city", { cache: "no-store" });
      if (!response.ok) {
        throw new Error(`City API returned ${response.status}`);
      }
      state.city = await response.json();
      renderStats();
      renderAnomalies();
      bindControls();
      updateClock();
      window.setInterval(updateClock, 1000);
      rebuildScene();
      requestAnimationFrame(loop);
    } catch (error) {
      const list = $("#anomalyList");
      list.replaceChildren();
      const failed = document.createElement("div");
      failed.className = "empty-row";
      failed.textContent = `Model failed to load: ${error.message}`;
      list.append(failed);
      showToast("Model API unavailable");
    }
  }

  if (makeRenderer()) {
    loadCity();
  }
})();
