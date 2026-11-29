(() => {
  "use strict";

  const $ = (selector) => document.querySelector(selector);
  const state = {
    scene: null,
    roughness: 0.18,
    exposureEV: 0,
    alignScale: 1,
    layerCoord: 0,
    dragging: false,
    interacted: false,
    yaw: -0.52,
    pitch: 0.20,
    distance: 4.85,
    lastPointerX: 0,
    lastPointerY: 0,
  };
  const dom = {
    canvas: $("#glCanvas"),
    stage: $("#stage"),
    loading: $("#loadingCover"),
    glStatus: $("#glStatus"),
    roughness: $("#roughness"),
    roughnessValue: $("#roughnessValue"),
    exposure: $("#exposure"),
    exposureValue: $("#exposureValue"),
    envImage: $("#envImage"),
    envLevel: $("#envLevel"),
    envLayerName: $("#envLayerName"),
    layerList: $("#layerList"),
    histogram: $("#histogram"),
    cameraReadout: $("#cameraReadout"),
    reflectionState: $("#reflectionState"),
    fps: $("#fpsValue"),
    clock: $("#sessionClock"),
    dragHint: $("#dragHint"),
  };

  const clamp = (value, min, max) => Math.max(min, Math.min(max, value));
  const fmt = (value, digits = 2) => Number(value).toFixed(digits);
  const signed = (value, digits = 2) => `${value >= 0 ? "+" : "−"}${Math.abs(value).toFixed(digits)}`;
  const debounce = (fn, delay) => {
    let timer = 0;
    return (...args) => {
      clearTimeout(timer);
      timer = setTimeout(() => fn(...args), delay);
    };
  };

  const query = new URLSearchParams(window.location.search);
  const queryNumber = (name, fallback) => {
    const value = Number(query.get(name));
    return Number.isFinite(value) ? value : fallback;
  };
  if (query.has("yaw")) state.yaw = queryNumber("yaw", state.yaw);
  if (query.has("pitch")) state.pitch = clamp(queryNumber("pitch", state.pitch), -1.05, 1.05);
  if (query.has("distance")) state.distance = clamp(queryNumber("distance", state.distance), 3.55, 7.4);
  if (query.has("roughness")) state.roughness = clamp(queryNumber("roughness", state.roughness), 0, 1);
  if (query.has("exposure")) state.exposureEV = clamp(queryNumber("exposure", 0), -2, 2);

  function layerCoord(roughness) {
    const levels = state.scene.environment.layers.map((layer) => layer.roughness);
    if (roughness <= levels[0]) return 0;
    for (let i = 0; i < levels.length - 1; i++) {
      if (roughness <= levels[i + 1]) {
        const t = (roughness - levels[i]) / (levels[i + 1] - levels[i]);
        return i + t;
      }
    }
    return levels.length - 1;
  }

  function populateScene(info) {
    state.scene = info;
    state.alignScale = info.capture.scale;
    $("#sphereSize").textContent = `${info.capture.size}²`;
    $("#captureSpec").textContent = `${info.capture.size} × ${info.capture.size} · FLOAT32`;
    $("#sphereExposure").textContent = `${signed(info.capture.ev)} EV`;
    $("#evTag").textContent = `${signed(info.capture.ev)} EV`;
    $("#cardValue").textContent = fmt(info.capture.grayValue, 4);
    $("#cardOffset").textContent = `${signed(info.capture.ev)} EV`;
    $("#envSize").textContent = `${info.environment.width} × ${info.environment.height}`;
    $("#peakValue").textContent = fmt(info.stats.peak, 1);
    $("#rangeValue").innerHTML = `${fmt(info.stats.rangeStops, 1)} <em>STOPS</em>`;
    $("#whiteValue").innerHTML = `${info.stats.pureWhite.toLocaleString()} <em>PX</em>`;
    $("#dataValue").innerHTML = `${fmt(info.stats.envelopeBytes / 1048576, 1)} <em>MB</em>`;
    $("#hdrReadout").textContent = `${fmt(info.stats.peak, 1)} HDR`;
    $("#histogramRange").textContent = `−16.6 → ${signed(Math.log2(info.stats.peak), 1)} EV`;
    renderHistogram(info.histogram);
    renderLayerButtons();
    updateEnvironmentPreview(true);
  }

  function renderHistogram(values) {
    dom.histogram.replaceChildren();
    values.forEach((value, index) => {
      const bar = document.createElement("i");
      bar.style.height = `${3 + Math.pow(value, 1.35) * 97}%`;
      bar.style.opacity = `${0.35 + value * 0.62}`;
      bar.title = `bin ${index + 1}`;
      dom.histogram.append(bar);
    });
  }

  function renderLayerButtons() {
    dom.layerList.replaceChildren();
    state.scene.environment.layers.forEach((layer, index) => {
      const button = document.createElement("button");
      button.type = "button";
      button.className = "layer-button";
      button.dataset.index = String(index);
      button.innerHTML = `<i></i>${layer.label}<span>${layer.roughness.toFixed(2)}</span>`;
      button.addEventListener("click", () => {
        dom.roughness.value = String(layer.roughness);
        setRoughness(layer.roughness);
      });
      dom.layerList.append(button);
    });
    updateLayerButtons();
  }

  function updateLayerButtons() {
    const nearest = Math.round(state.layerCoord);
    dom.layerList.querySelectorAll(".layer-button").forEach((button, index) => {
      button.classList.toggle("active", index === nearest);
    });
  }

  function setRoughness(value) {
    state.roughness = clamp(value, 0, 1);
    state.layerCoord = layerCoord(state.roughness);
    dom.roughnessValue.textContent = fmt(state.roughness, 2);
    updateLayerButtons();
    updateEnvironmentPreview(false);
    if (state.gl) {
      state.gl.setLayerCoord(state.layerCoord);
      state.gl.requestRender();
    }
  }

  const updateEnvironmentPreview = debounce((immediate) => {
    const index = clamp(Math.round(state.layerCoord), 0, 4);
    const layer = state.scene.environment.layers[index];
    dom.envImage.src = `/api/environment.png?level=${index}`;
    dom.envLevel.textContent = `${layer.label} / ${index === 0 ? "SOURCE" : "PREFILTER"}`;
    dom.envLayerName.textContent = `ROUGHNESS ${layer.roughness.toFixed(2)}`;
    if (immediate) {
      dom.envImage.src = `/api/environment.png?level=${index}`;
    }
  }, 120);

  function setExposure(ev) {
    state.exposureEV = clamp(ev, -2, 2);
    dom.exposureValue.textContent = `${signed(state.exposureEV)} EV`;
    if (state.gl) {
      state.gl.setExposure(state.alignScale * Math.pow(2, state.exposureEV));
      state.gl.requestRender();
    }
  }

  function updateClock() {
    const now = new Date();
    dom.clock.textContent = `${now.toLocaleTimeString("en-GB", {
      hour12: false,
      timeZone: "Asia/Shanghai",
    })} CST`;
  }

  function wireControls() {
    dom.roughness.addEventListener("input", (event) => setRoughness(Number(event.target.value)));
    dom.exposure.addEventListener("input", (event) => setExposure(Number(event.target.value)));
    $("#resetControls").addEventListener("click", () => {
      dom.roughness.value = "0.18";
      dom.exposure.value = "0";
      setRoughness(0.18);
      setExposure(0);
    });
    $("#resetView").addEventListener("click", resetCamera);

    dom.canvas.addEventListener("pointerdown", (event) => {
      state.dragging = true;
      state.lastPointerX = event.clientX;
      state.lastPointerY = event.clientY;
      dom.canvas.setPointerCapture(event.pointerId);
      dom.dragHint.classList.add("hidden");
      markInteraction();
    });
    dom.canvas.addEventListener("pointermove", (event) => {
      if (!state.dragging) return;
      const dx = event.clientX - state.lastPointerX;
      const dy = event.clientY - state.lastPointerY;
      state.lastPointerX = event.clientX;
      state.lastPointerY = event.clientY;
      state.yaw -= dx * 0.006;
      state.pitch = clamp(state.pitch + dy * 0.004, -1.05, 1.05);
      state.gl.requestRender();
    });
    const endDrag = (event) => {
      state.dragging = false;
      if (dom.canvas.hasPointerCapture(event.pointerId)) {
        dom.canvas.releasePointerCapture(event.pointerId);
      }
    };
    dom.canvas.addEventListener("pointerup", endDrag);
    dom.canvas.addEventListener("pointercancel", endDrag);
    dom.canvas.addEventListener("wheel", (event) => {
      event.preventDefault();
      state.distance = clamp(state.distance + event.deltaY * 0.0025, 3.55, 7.4);
      markInteraction();
      state.gl.requestRender();
    }, { passive: false });
  }

  function markInteraction() {
    if (state.interacted) return;
    state.interacted = true;
    dom.reflectionState.textContent = "LIVE / WORLD LOCK";
  }

  function resetCamera() {
    state.yaw = -0.52;
    state.pitch = 0.20;
    state.distance = 4.85;
    if (state.gl) state.gl.requestRender();
  }

  function normalize3(v) {
    const length = Math.hypot(v[0], v[1], v[2]) || 1;
    return [v[0] / length, v[1] / length, v[2] / length];
  }

  function cross3(a, b) {
    return [
      a[1] * b[2] - a[2] * b[1],
      a[2] * b[0] - a[0] * b[2],
      a[0] * b[1] - a[1] * b[0],
    ];
  }

  function dot3(a, b) {
    return a[0] * b[0] + a[1] * b[1] + a[2] * b[2];
  }

  function rotateAxis(v, axis, angle) {
    const c = Math.cos(angle);
    const s = Math.sin(angle);
    const part = cross3(axis, v);
    const axial = dot3(axis, v) * (1 - c);
    return [
      v[0] * c + part[0] * s + axis[0] * axial,
      v[1] * c + part[1] * s + axis[1] * axial,
      v[2] * c + part[2] * s + axis[2] * axial,
    ];
  }

  function mat4Multiply(a, b) {
    const out = new Float32Array(16);
    for (let column = 0; column < 4; column++) {
      for (let row = 0; row < 4; row++) {
        out[column * 4 + row] =
          a[row] * b[column * 4] +
          a[4 + row] * b[column * 4 + 1] +
          a[8 + row] * b[column * 4 + 2] +
          a[12 + row] * b[column * 4 + 3];
      }
    }
    return out;
  }

  function perspective(fovy, aspect, near, far) {
    const f = 1 / Math.tan(fovy / 2);
    const out = new Float32Array(16);
    out[0] = f / aspect;
    out[5] = f;
    out[10] = (far + near) / (near - far);
    out[11] = -1;
    out[14] = (2 * far * near) / (near - far);
    return out;
  }

  function lookAt(eye, target, up) {
    const z = normalize3([eye[0] - target[0], eye[1] - target[1], eye[2] - target[2]]);
    const x = normalize3(cross3(up, z));
    const y = cross3(z, x);
    return new Float32Array([
      x[0], y[0], z[0], 0,
      x[1], y[1], z[1], 0,
      x[2], y[2], z[2], 0,
      -dot3(x, eye), -dot3(y, eye), -dot3(z, eye), 1,
    ]);
  }

  function rotationX(angle) {
    const c = Math.cos(angle);
    const s = Math.sin(angle);
    return new Float32Array([1, 0, 0, 0, 0, c, s, 0, 0, -s, c, 0, 0, 0, 0, 1]);
  }

  function rotationY(angle) {
    const c = Math.cos(angle);
    const s = Math.sin(angle);
    return new Float32Array([c, 0, -s, 0, 0, 1, 0, 0, s, 0, c, 0, 0, 0, 0, 1]);
  }

  function buildTorusKnot(segments = 420, tubeSegments = 40) {
    const curve = (u) => {
      const t = u * Math.PI * 2;
      const radius = 1.03 + 0.35 * Math.cos(3 * t);
      return [radius * Math.cos(2 * t), 0.35 * Math.sin(3 * t), radius * Math.sin(2 * t)];
    };
    const tangents = [];
    const frames = [];
    const step = 1 / segments;
    for (let i = 0; i <= segments; i++) {
      const u = i * step;
      const p0 = curve(u - step * 0.25);
      const p1 = curve(u + step * 0.25);
      const tangent = normalize3([p1[0] - p0[0], p1[1] - p0[1], p1[2] - p0[2]]);
      tangents.push(tangent);
      let normal;
      if (i === 0) {
        const helper = Math.abs(tangent[1]) < 0.8 ? [0, 1, 0] : [1, 0, 0];
        normal = normalize3(cross3(helper, tangent));
      } else {
        const previous = frames[i - 1].normal;
        const projection = dot3(previous, tangent);
        normal = normalize3([
          previous[0] - tangent[0] * projection,
          previous[1] - tangent[1] * projection,
          previous[2] - tangent[2] * projection,
        ]);
      }
      frames.push({ normal, tangent });
    }
    const start = frames[0].normal;
    const finish = frames[segments].normal;
    const twist = Math.atan2(dot3(cross3(start, finish), tangents[0]), dot3(start, finish));
    const positions = new Float32Array(segments * tubeSegments * 3);
    const normals = new Float32Array(segments * tubeSegments * 3);
    const indices = new Uint16Array(segments * tubeSegments * 6);
    const tubeRadius = 0.195;
    for (let i = 0; i < segments; i++) {
      const u = i * step;
      const point = curve(u);
      const frame = frames[i];
      const correctedNormal = rotateAxis(frame.normal, frame.tangent, -twist * u);
      const binormal = normalize3(cross3(frame.tangent, correctedNormal));
      for (let j = 0; j < tubeSegments; j++) {
        const angle = (j / tubeSegments) * Math.PI * 2;
        const cos = Math.cos(angle);
        const sin = Math.sin(angle);
        const nx = correctedNormal[0] * cos + binormal[0] * sin;
        const ny = correctedNormal[1] * cos + binormal[1] * sin;
        const nz = correctedNormal[2] * cos + binormal[2] * sin;
        const vertex = (i * tubeSegments + j) * 3;
        positions[vertex] = point[0] + nx * tubeRadius;
        positions[vertex + 1] = point[1] + ny * tubeRadius;
        positions[vertex + 2] = point[2] + nz * tubeRadius;
        normals[vertex] = nx;
        normals[vertex + 1] = ny;
        normals[vertex + 2] = nz;
      }
    }
    let cursor = 0;
    for (let i = 0; i < segments; i++) {
      const nextI = (i + 1) % segments;
      for (let j = 0; j < tubeSegments; j++) {
        const nextJ = (j + 1) % tubeSegments;
        const a = i * tubeSegments + j;
        const b = nextI * tubeSegments + j;
        const c = nextI * tubeSegments + nextJ;
        const d = i * tubeSegments + nextJ;
        indices[cursor++] = a;
        indices[cursor++] = b;
        indices[cursor++] = d;
        indices[cursor++] = b;
        indices[cursor++] = c;
        indices[cursor++] = d;
      }
    }
    return { positions, normals, indices };
  }

  const vertexShaderSource = `#version 300 es
    precision highp float;
    layout(location = 0) in vec3 aPosition;
    layout(location = 1) in vec3 aNormal;
    uniform mat4 uViewProjection;
    uniform mat4 uModel;
    out vec3 vWorldPosition;
    out vec3 vWorldNormal;
    void main() {
      vec4 world = uModel * vec4(aPosition, 1.0);
      vWorldPosition = world.xyz;
      vWorldNormal = mat3(uModel) * aNormal;
      gl_Position = uViewProjection * world;
    }
  `;

  const fragmentShaderSource = `#version 300 es
    precision highp float;
    precision highp sampler2D;

    in vec3 vWorldPosition;
    in vec3 vWorldNormal;
    out vec4 outColor;

    uniform vec3 uCameraPosition;
    uniform float uExposure;
    uniform float uLayerCoord;
    uniform ivec2 uEnvSize;
    uniform sampler2D uEnv0;
    uniform sampler2D uEnv1;
    uniform sampler2D uEnv2;
    uniform sampler2D uEnv3;
    uniform sampler2D uEnv4;

    const float PI = 3.14159265359;

    vec2 directionToUV(vec3 d) {
      float lon = atan(d.x, d.z);
      float lat = asin(clamp(d.y, -1.0, 1.0));
      return vec2(lon / (2.0 * PI) + 0.5, 0.5 - lat / PI);
    }

    ivec2 wrappedTexel(int x, int y) {
      int width = uEnvSize.x;
      int height = uEnvSize.y;
      x = ((x % width) + width) % width;
      y = clamp(y, 0, height - 1);
      return ivec2(x, y);
    }

    vec3 sampleLayer(sampler2D layer, vec2 uv) {
      vec2 p = uv * vec2(uEnvSize) - 0.5;
      vec2 base = floor(p);
      vec2 f = fract(p);
      int x = int(base.x);
      int y = int(base.y);
      vec3 c00 = texelFetch(layer, wrappedTexel(x, y), 0).rgb;
      vec3 c10 = texelFetch(layer, wrappedTexel(x + 1, y), 0).rgb;
      vec3 c01 = texelFetch(layer, wrappedTexel(x, y + 1), 0).rgb;
      vec3 c11 = texelFetch(layer, wrappedTexel(x + 1, y + 1), 0).rgb;
      return mix(mix(c00, c10, f.x), mix(c01, c11, f.x), f.y);
    }

    vec3 sampleHDR(vec3 direction) {
      vec2 uv = directionToUV(direction);
      vec3 a;
      vec3 b;
      float coord = clamp(uLayerCoord, 0.0, 4.0);
      int low = int(floor(coord));
      int high = min(low + 1, 4);
      float blend = fract(coord);
      if (low == 0) a = sampleLayer(uEnv0, uv);
      else if (low == 1) a = sampleLayer(uEnv1, uv);
      else if (low == 2) a = sampleLayer(uEnv2, uv);
      else if (low == 3) a = sampleLayer(uEnv3, uv);
      else a = sampleLayer(uEnv4, uv);
      if (high == 1) b = sampleLayer(uEnv1, uv);
      else if (high == 2) b = sampleLayer(uEnv2, uv);
      else if (high == 3) b = sampleLayer(uEnv3, uv);
      else b = sampleLayer(uEnv4, uv);
      return mix(a, b, blend);
    }

    float luminance(vec3 c) {
      return dot(c, vec3(0.2126, 0.7152, 0.0722));
    }

    vec3 displayToneMap(vec3 color) {
      color *= uExposure;
      float l = max(0.0, luminance(color));
      float shoulder = pow(l / (1.0 + l), 0.92);
      color *= shoulder / max(l, 0.00001);
      float gray = luminance(color);
      color = mix(vec3(gray), color, 1.18);
      color = max(color, vec3(0.0));
      float peak = max(color.r, max(color.g, color.b));
      if (peak > 0.90) color *= 0.90 / peak;
      color = pow(color, vec3(1.0 / 2.2));
      color = color * 0.76 + smoothstep(0.0, 1.0, color) * 0.24;
      return clamp(color, 0.0, 1.0);
    }

    void main() {
      vec3 N = normalize(vWorldNormal);
      vec3 V = normalize(uCameraPosition - vWorldPosition);
      if (dot(N, V) < 0.0) N = -N;
      vec3 R = reflect(-V, N);
      float NdotV = clamp(dot(N, V), 0.0, 1.0);

      vec3 environment = sampleHDR(R);
      vec3 F0 = vec3(0.88, 0.92, 0.96);
      vec3 fresnel = F0 + (vec3(1.0) - F0) * pow(1.0 - NdotV, 5.0);
      vec3 steel = mix(vec3(0.72, 0.79, 0.84), vec3(0.98, 0.96, 0.92), 0.28);
      vec3 color = environment * mix(vec3(0.80), vec3(1.0), fresnel) * steel;
      color += environment * pow(1.0 - NdotV, 3.0) * 0.055;
      color += vec3(0.010, 0.015, 0.019) * pow(1.0 - NdotV, 2.0);

      outColor = vec4(displayToneMap(color), 1.0);
    }
  `;

  async function createRenderer(canvas, info, envelope) {
    const gl = canvas.getContext("webgl2", {
      alpha: true,
      antialias: true,
      depth: true,
      premultipliedAlpha: false,
      powerPreference: "high-performance",
    });
    if (!gl) throw new Error("WebGL2 is not available in this browser");

    const compile = (type, source, label) => {
      const shader = gl.createShader(type);
      gl.shaderSource(shader, source);
      gl.compileShader(shader);
      if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS)) {
        throw new Error(`${label}: ${gl.getShaderInfoLog(shader)}`);
      }
      return shader;
    };
    const program = gl.createProgram();
    gl.attachShader(program, compile(gl.VERTEX_SHADER, vertexShaderSource, "vertex shader"));
    gl.attachShader(program, compile(gl.FRAGMENT_SHADER, fragmentShaderSource, "fragment shader"));
    gl.linkProgram(program);
    if (!gl.getProgramParameter(program, gl.LINK_STATUS)) {
      throw new Error(`program link: ${gl.getProgramInfoLog(program)}`);
    }

    const width = info.environment.width;
    const height = info.environment.height;
    const layerCount = info.environment.layers.length;
    const layerBytes = width * height * 16;
    if (envelope.byteLength !== layerCount * layerBytes) {
      throw new Error(`HDR envelope size ${envelope.byteLength}, expected ${layerCount * layerBytes}`);
    }

    const textures = [];
    gl.pixelStorei(gl.UNPACK_ALIGNMENT, 1);
    for (let index = 0; index < layerCount; index++) {
      const texture = gl.createTexture();
      gl.activeTexture(gl.TEXTURE0 + index);
      gl.bindTexture(gl.TEXTURE_2D, texture);
      const layer = new Float32Array(envelope, index * layerBytes, width * height * 4);
      gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA32F, width, height, 0, gl.RGBA, gl.FLOAT, layer);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.REPEAT);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
      textures.push(texture);
    }

    const mesh = buildTorusKnot();
    const vao = gl.createVertexArray();
    gl.bindVertexArray(vao);
    const positionBuffer = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, positionBuffer);
    gl.bufferData(gl.ARRAY_BUFFER, mesh.positions, gl.STATIC_DRAW);
    gl.enableVertexAttribArray(0);
    gl.vertexAttribPointer(0, 3, gl.FLOAT, false, 0, 0);
    const normalBuffer = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, normalBuffer);
    gl.bufferData(gl.ARRAY_BUFFER, mesh.normals, gl.STATIC_DRAW);
    gl.enableVertexAttribArray(1);
    gl.vertexAttribPointer(1, 3, gl.FLOAT, false, 0, 0);
    const indexBuffer = gl.createBuffer();
    gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, indexBuffer);
    gl.bufferData(gl.ELEMENT_ARRAY_BUFFER, mesh.indices, gl.STATIC_DRAW);
    gl.bindVertexArray(null);

    const uniform = (name) => gl.getUniformLocation(program, name);
    const locations = {
      viewProjection: uniform("uViewProjection"),
      model: uniform("uModel"),
      cameraPosition: uniform("uCameraPosition"),
      exposure: uniform("uExposure"),
      layerCoord: uniform("uLayerCoord"),
      envSize: uniform("uEnvSize"),
      env: [0, 1, 2, 3, 4].map((index) => uniform(`uEnv${index}`)),
    };

    gl.useProgram(program);
    gl.uniform1i(locations.env[0], 0);
    gl.uniform1i(locations.env[1], 1);
    gl.uniform1i(locations.env[2], 2);
    gl.uniform1i(locations.env[3], 3);
    gl.uniform1i(locations.env[4], 4);
    gl.uniform2i(locations.envSize, width, height);
    gl.enable(gl.DEPTH_TEST);
    gl.depthFunc(gl.LEQUAL);
    gl.enable(gl.CULL_FACE);
    gl.cullFace(gl.BACK);
    gl.disable(gl.BLEND);
    gl.clearColor(0, 0, 0, 0);

    let layerCoord = 0;
    let exposure = 1;
    let viewportWidth = 0;
    let viewportHeight = 0;
    let frameCount = 0;
    let lastFpsTime = performance.now();
    let running = false;

    const resize = () => {
      const rect = canvas.getBoundingClientRect();
      const pixelRatio = Math.min(window.devicePixelRatio || 1, 1.5);
      const nextWidth = Math.max(1, Math.round(rect.width * pixelRatio));
      const nextHeight = Math.max(1, Math.round(rect.height * pixelRatio));
      if (nextWidth === viewportWidth && nextHeight === viewportHeight) return;
      viewportWidth = nextWidth;
      viewportHeight = nextHeight;
      canvas.width = nextWidth;
      canvas.height = nextHeight;
      gl.viewport(0, 0, nextWidth, nextHeight);
    };

    const draw = () => {
      resize();
      if (viewportWidth < 2 || viewportHeight < 2) return;
      gl.clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT);
      const aspect = viewportWidth / viewportHeight;
      const cosPitch = Math.cos(state.pitch);
      const eye = [
        Math.sin(state.yaw) * cosPitch * state.distance,
        Math.sin(state.pitch) * state.distance,
        Math.cos(state.yaw) * cosPitch * state.distance,
      ];
      const view = lookAt(eye, [0, 0, 0], [0, 1, 0]);
      const projection = perspective((40 * Math.PI) / 180, aspect, 0.08, 40);
      const viewProjection = mat4Multiply(projection, view);
      const model = mat4Multiply(rotationY(0.26), rotationX(-0.72));

      gl.useProgram(program);
      gl.bindVertexArray(vao);
      gl.uniformMatrix4fv(locations.viewProjection, false, viewProjection);
      gl.uniformMatrix4fv(locations.model, false, model);
      gl.uniform3fv(locations.cameraPosition, eye);
      gl.uniform1f(locations.exposure, exposure);
      gl.uniform1f(locations.layerCoord, layerCoord);
      for (let index = 0; index < textures.length; index++) {
        gl.activeTexture(gl.TEXTURE0 + index);
        gl.bindTexture(gl.TEXTURE_2D, textures[index]);
      }
      gl.drawElements(gl.TRIANGLES, mesh.indices.length, gl.UNSIGNED_SHORT, 0);
      gl.bindVertexArray(null);

      const yawDegrees = ((state.yaw * 180) / Math.PI % 360 + 360) % 360;
      dom.cameraReadout.textContent = `CAM · ${yawDegrees.toFixed(1)}° / ${signed(
        (state.pitch * 180) / Math.PI,
        1,
      )}°`;
    };

    const animate = (now) => {
      draw();
      frameCount++;
      if (now - lastFpsTime > 900) {
        const fps = Math.round((frameCount * 1000) / (now - lastFpsTime));
        dom.fps.textContent = fps >= 30 ? `${fps} FPS` : "LIVE";
        frameCount = 0;
        lastFpsTime = now;
      }
      requestAnimationFrame(animate);
    };

    const resizeObserver = new ResizeObserver(() => {
      resize();
    });
    resizeObserver.observe(canvas);
    resize();

    return {
      setLayerCoord(value) {
        layerCoord = value;
      },
      setExposure(value) {
        exposure = value;
      },
      requestRender() {
        if (!running) draw();
      },
      start() {
        if (running) return;
        running = true;
        lastFpsTime = performance.now();
        requestAnimationFrame(animate);
      },
    };
  }

  async function boot() {
    updateClock();
    setInterval(updateClock, 1000);
    try {
      const response = await fetch("/api/scene", { cache: "no-store" });
      if (!response.ok) throw new Error(`scene metadata: ${response.status}`);
      const info = await response.json();
      populateScene(info);
      const envelope = await fetch(info.environment.dataUrl).then((res) => {
        if (!res.ok) throw new Error(`HDR envelope: ${res.status}`);
        return res.arrayBuffer();
      });
      state.layerCoord = layerCoord(state.roughness);
      state.gl = await createRenderer(dom.canvas, info, envelope);
      state.gl.setLayerCoord(state.layerCoord);
      state.gl.setExposure(state.alignScale * Math.pow(2, state.exposureEV));
      dom.loading.classList.add("hidden");
      dom.glStatus.innerHTML = '<i class="pulse"></i> WEBGL2 / LIVE';
      wireControls();
      dom.roughness.value = String(state.roughness);
      dom.exposure.value = String(state.exposureEV);
      setRoughness(state.roughness);
      setExposure(state.exposureEV);
      state.gl.start();
    } catch (error) {
      console.error(error);
      dom.glStatus.textContent = "RENDER ERROR";
      dom.loading.querySelector("strong").textContent = "UNABLE TO START RENDERER";
      dom.loading.querySelector("small").textContent = String(error.message || error);
    }
  }

  boot();
})();
