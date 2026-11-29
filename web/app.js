"use strict";

(() => {
  const canvas = document.getElementById("scene");
  const ctx = canvas.getContext("2d");
  const tooltip = document.getElementById("scene-tooltip");
  const frame = document.getElementById("scene-frame");
  const timeline = document.getElementById("timeline");

  const state = {
    data: null,
    layers: {
      ribbon: true,
      axes: true,
      turns: true,
      gouges: true,
      fixtures: true,
      shade: true,
    },
    view: {
      yaw: -0.62,
      pitch: 0.52,
      zoom: 1,
      panX: 0,
      panY: 0,
    },
    progress: 1,
    playing: false,
    playFrom: 0,
    playStarted: 0,
    dragging: false,
    dragStart: null,
    hoverIndex: -1,
    pointer: { x: 0, y: 0 },
    drawRequest: 0,
    camera: null,
    reducedMotion: window.matchMedia("(prefers-reduced-motion: reduce)").matches,
  };

  function boot() {
    bindEvents();
    resizeCanvas();
    fetch("/api/simulation", { cache: "no-store" })
      .then((response) => {
        if (!response.ok) throw new Error(`HTTP ${response.status}`);
        return response.json();
      })
      .then((data) => {
        state.data = data;
        hydrateUI();
        requestDraw();
      })
      .catch((error) => {
        showLoadError(error);
      });
  }

  function resizeCanvas() {
    const rect = canvas.getBoundingClientRect();
    const dpr = Math.min(window.devicePixelRatio || 1, 2);
    const width = Math.max(1, Math.round(rect.width * dpr));
    const height = Math.max(1, Math.round(rect.height * dpr));
    if (canvas.width !== width || canvas.height !== height) {
      canvas.width = width;
      canvas.height = height;
    }
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    requestDraw();
  }

  function requestDraw() {
    if (state.drawRequest) return;
    state.drawRequest = requestAnimationFrame(() => {
      state.drawRequest = 0;
      drawScene();
    });
  }

  function showLoadError(error) {
    const list = document.getElementById("audit-list");
    if (list) {
      list.innerHTML = `<div class="audit-empty">无法读取仿真数据<br>${escapeHTML(error.message)}</div>`;
    }
    document.getElementById("header-state").innerHTML =
      '<span class="state-dot" style="background:#ff5a70"></span><span>API OFFLINE</span>';
  }

  function hydrateUI() {
    const data = state.data;
    const stats = data.stats;
    const set = (id, value) => {
      const node = document.getElementById(id);
      if (node) node.textContent = value;
    };

    set("collision-state", stats.fixtureCollision ? "检测到干涉" : "校验通过");
    set("clearance-value", `${stats.fixtureCollision ? "−" : "+"}${fmt(stats.minClearance, 2)} `);
    document.getElementById("clearance-value").insertAdjacentHTML(
      "beforeend",
      "<small>mm</small>",
    );
    const fill = document.getElementById("clearance-fill");
    fill.style.width = `${Math.max(6, Math.min(100, (stats.minClearance / 5) * 100))}%`;
    set("stat-length", fmt(stats.pathLength, 0));
    set("stat-cut", fmt(stats.cuttingLength, 0));
    set("stat-rapid", fmt(stats.rapidLength, 0));
    set("stat-turns", `${stats.sharpTurnCount}`);
    document.getElementById("stat-turns").insertAdjacentHTML("beforeend", "<small>处</small>");
    set("stat-gouges", `${stats.gougeCount}`);
    document.getElementById("stat-gouges").insertAdjacentHTML("beforeend", "<small>处</small>");
    set("axis-tilt", `${fmt(stats.maxAxisTilt, 1)}°`);
    set("status-points", `${data.path.length}`);
    set("status-pill", `夹具净空 +${fmt(stats.minClearance, 2)} mm`);
    set("process-mode", data.operation.split(" / ")[0]);
    set("process-tool", `Ø${fmt(data.tool.diameter, 1)} 球头`);
    set("process-tilt", `${fmt(stats.maxAxisTilt, 1)}°`);
    set("process-samples", `${data.path.length} 点`);
    set("pass-label", `PASS ${String(data.stats.passCount).padStart(2, "0")} / ${String(data.stats.passCount).padStart(2, "0")}`);
    set("progress-label", "100% · 完整轨迹");
    set("playback-time", `${formatTime(playbackSeconds(1))} / ${formatTime(playbackSeconds(1))}`);
    prepareGeometry();

    if (stats.fixtureCollision) {
      document.getElementById("safety-orbit").classList.add("is-bad");
      document.getElementById("collision-state").style.color = "var(--danger)";
    }

    const auditCount = stats.sharpTurnCount + stats.gougeCount;
    set("audit-count", `${auditCount}`);
    if (auditCount === 0) {
      document.getElementById("audit-count").style.borderColor = "rgba(105,230,174,.3)";
      document.getElementById("audit-count").style.color = "var(--green)";
    }
    document.getElementById("header-state").innerHTML = `
      <span class="state-dot" style="background:${auditCount ? "var(--amber)" : "var(--green)"}"></span>
      <span>${auditCount ? `${auditCount} REVIEW ITEMS` : "ALL CLEAR"}</span>`;
    buildAuditList();
    updateTimeline();
  }

  function buildAuditList() {
    const data = state.data;
    const list = document.getElementById("audit-list");
    const items = [];

    for (const turn of data.sharpTurns) {
      items.push(`
        <div class="audit-item">
          <div class="audit-title"><span>局部急转</span><span class="audit-code">PASS ${String(turn.pass + 1).padStart(2, "0")}</span></div>
          <div class="audit-detail">转角 ${fmt(turn.angle, 1)}° · 半径 R${fmt(turn.radius, 1)}<br>刀轴摆角 ${fmt(turn.axisSwing, 1)}° · 机床碰撞风险</div>
          <span class="audit-source">KINEMATIC REVIEW</span>
        </div>`);
    }

    for (const gouge of data.gouges) {
      items.push(`
        <div class="audit-item">
          <div class="audit-title"><span>过切标记</span><span class="audit-code">PASS ${String(gouge.pass + 1).padStart(2, "0")}</span></div>
          <div class="audit-detail">Z 偏差 −${fmt(gouge.depth, 2)} mm<br>标记半径 ${fmt(gouge.radius, 1)} mm</div>
          <span class="audit-source">STOCK DEVIATION</span>
        </div>`);
    }

    items.push(`
      <div class="audit-item is-safe">
        <div class="audit-title"><span>夹具干涉检查</span><span class="audit-code">PASS</span></div>
        <div class="audit-detail">4 组夹具 AABB · 插值采样<br>最小刀具体净空 +${fmt(data.stats.minClearance, 2)} mm</div>
        <span class="audit-source">SWEEP ENVELOPE</span>
      </div>`);

    list.innerHTML = items.join("");
  }

  function fmt(value, digits) {
    if (!Number.isFinite(value)) return "—";
    return value.toLocaleString("zh-CN", {
      minimumFractionDigits: digits,
      maximumFractionDigits: digits,
    });
  }

  function formatTime(seconds) {
    const minutes = Math.floor(seconds / 60);
    const rest = Math.floor(seconds % 60);
    const tenths = Math.floor((seconds % 1) * 10);
    return `${String(minutes).padStart(2, "0")}:${String(rest).padStart(2, "0")}.${tenths}`;
  }

  function playbackSeconds(progress) {
    return 15 * progress;
  }

  function escapeHTML(value) {
    return String(value)
      .replaceAll("&", "&amp;")
      .replaceAll("<", "&lt;")
      .replaceAll(">", "&gt;")
      .replaceAll('"', "&quot;");
  }

  function buildCamera(width, height, includePan = true) {
    const cos = Math.cos(state.view.yaw);
    const sin = Math.sin(state.view.yaw);
    const pitch = state.view.pitch;
    const center = { x: 0, y: 0, z: 20 };
    const raw = (p) => {
      const dx = p.x - center.x;
      const dy = p.y - center.y;
      const dz = p.z - center.z;
      const rx = dx * cos - dy * sin;
      const ry = dx * sin + dy * cos;
      return {
        x: rx,
        y: ry * Math.sin(pitch) - dz * Math.cos(pitch),
        d: ry * Math.cos(pitch) + dz * Math.sin(pitch),
      };
    };

    const samples = [];
    const pushCorners = (box) => {
      for (const x of [box.min.x, box.max.x]) {
        for (const y of [box.min.y, box.max.y]) {
          for (const z of [box.min.z, box.max.z]) samples.push({ x, y, z });
        }
      }
    };
    if (state.data) {
      pushCorners(state.data.table);
      pushCorners(state.data.workpiece);
      state.data.fixtures.forEach((fixture) => pushCorners(fixture.box));
      state.data.path.forEach((p, i) => {
        if (i % 9 === 0 || p.rapid) samples.push(p);
      });
      state.data.sharpTurns.forEach((p) => samples.push(p));
      state.data.gouges.forEach((p) => samples.push(p));
    }

    let minX = -120;
    let maxX = 120;
    let minY = -30;
    let maxY = 130;
    if (samples.length) {
      const projected = samples.map(raw);
      minX = Math.min(...projected.map((p) => p.x));
      maxX = Math.max(...projected.map((p) => p.x));
      minY = Math.min(...projected.map((p) => p.y));
      maxY = Math.max(...projected.map((p) => p.y));
    }

    const spanX = Math.max(1, maxX - minX);
    const spanY = Math.max(1, maxY - minY);
    const scale = Math.min((width - 52) / spanX, (height - 88) / spanY) * 0.97 * state.view.zoom;
    const panX = includePan ? state.view.panX : 0;
    const panY = includePan ? state.view.panY : 0;
    return {
      scale,
      cos,
      sin,
      pitch,
      center,
      raw,
      project: (p) => {
        const r = raw(p);
        return {
          x: r.x * scale + width * 0.51 + panX,
          y: r.y * scale + height * 0.515 + panY,
          d: r.d,
        };
      },
    };
  }

  function getCamera() {
    if (!state.camera) {
      const rect = canvas.getBoundingClientRect();
      state.camera = buildCamera(rect.width, rect.height);
    }
    return state.camera;
  }

  function invalidateCamera() {
    state.camera = null;
  }

  function hexToRgb(hex) {
    const clean = hex.replace("#", "");
    const value = parseInt(
      clean.length === 3 ? clean.split("").map((c) => c + c).join("") : clean,
      16,
    );
    return {
      r: (value >> 16) & 255,
      g: (value >> 8) & 255,
      b: value & 255,
    };
  }

  function mixRgb(a, b, amount) {
    return {
      r: Math.round(a.r + (b.r - a.r) * amount),
      g: Math.round(a.g + (b.g - a.g) * amount),
      b: Math.round(a.b + (b.b - a.b) * amount),
    };
  }

  function shadeRgb(rgb, factor) {
    return {
      r: Math.max(0, Math.min(255, Math.round(rgb.r * factor))),
      g: Math.max(0, Math.min(255, Math.round(rgb.g * factor))),
      b: Math.max(0, Math.min(255, Math.round(rgb.b * factor))),
    };
  }

  function rgba(rgb, alpha = 1) {
    return `rgba(${rgb.r},${rgb.g},${rgb.b},${alpha})`;
  }

  function paletteColor(key) {
    return hexToRgb(state.data.palette[key]);
  }

  function pathColor(point) {
    if (point.rapid) return paletteColor("rapid");
    return point.cutDir > 0 ? paletteColor("forward") : paletteColor("reverse");
  }

  function withDrawPolygon(points, fill, stroke, width = 1) {
    if (points.length < 3) return;
    ctx.beginPath();
    ctx.moveTo(points[0].x, points[0].y);
    for (let i = 1; i < points.length; i++) ctx.lineTo(points[i].x, points[i].y);
    ctx.closePath();
    if (fill) {
      ctx.fillStyle = fill;
      ctx.fill();
    }
    if (stroke) {
      ctx.strokeStyle = stroke;
      ctx.lineWidth = width;
      ctx.stroke();
    }
  }

  function drawLine(a, b, stroke, width = 1, dash = []) {
    ctx.save();
    ctx.beginPath();
    ctx.moveTo(a.x, a.y);
    ctx.lineTo(b.x, b.y);
    ctx.strokeStyle = stroke;
    ctx.lineWidth = width;
    ctx.setLineDash(dash);
    ctx.stroke();
    ctx.restore();
  }

  function boxFaces(box) {
    const { min, max } = box;
    const p = (x, y, z) => ({ x, y, z });
    const a = p(min.x, min.y, min.z);
    const b = p(max.x, min.y, min.z);
    const c = p(max.x, max.y, min.z);
    const d = p(min.x, max.y, min.z);
    const e = p(min.x, min.y, max.z);
    const f = p(max.x, min.y, max.z);
    const g = p(max.x, max.y, max.z);
    const h = p(min.x, max.y, max.z);
    return [
      { pts: [e, f, g, h], normal: { x: 0, y: 0, z: 1 }, kind: "top" },
      { pts: [a, b, f, e], normal: { x: 0, y: -1, z: 0 }, kind: "side" },
      { pts: [b, c, g, f], normal: { x: 1, y: 0, z: 0 }, kind: "side" },
      { pts: [c, d, h, g], normal: { x: 0, y: 1, z: 0 }, kind: "side" },
      { pts: [d, a, e, h], normal: { x: -1, y: 0, z: 0 }, kind: "side" },
      { pts: [a, b, c, d], normal: { x: 0, y: 0, z: -1 }, kind: "bottom" },
    ];
  }

  function drawBox(box, baseRgb, options = {}) {
    const camera = getCamera();
    const light = { x: -0.36, y: -0.48, z: 0.8 };
    const faces = boxFaces(box)
      .map((face) => {
        const projected = face.pts.map(camera.project);
        const depth = projected.reduce((sum, p) => sum + p.d, 0) / projected.length;
        return { ...face, projected, depth };
      })
      .sort((a, b) => a.depth - b.depth);

    for (const face of faces) {
      const dot = face.normal.x * light.x + face.normal.y * light.y + face.normal.z * light.z;
      const factor = face.kind === "top" ? 1.18 : 0.56 + Math.max(0, dot) * 0.42;
      const fill = rgba(shadeRgb(baseRgb, factor), options.alpha ?? 0.95);
      withDrawPolygon(face.projected, fill, options.stroke ?? "rgba(5,10,13,.55)", 0.8);
    }
    return faces;
  }
  function drawScene() {
    if (!state.data) return;
    const rect = canvas.getBoundingClientRect();
    const width = rect.width;
    const height = rect.height;
    if (width < 2 || height < 2) return;
    invalidateCamera();
    const camera = getCamera();

    ctx.clearRect(0, 0, width, height);
    drawBackdrop(width, height);
    drawTable(camera);
    drawWorkpiece(camera);
    drawSurface(camera);
    if (state.layers.gouges) drawGougePatches(camera);
    if (state.layers.fixtures) drawFixtures(camera);
    if (state.layers.ribbon) drawRibbon(camera);
    if (state.layers.axes) drawAxes(camera);
    drawPathHead(camera);
    state.callouts = [];
    if (state.layers.turns) drawSharpTurns(camera);
    if (state.layers.gouges) drawGougePins(camera);
    drawCallouts();
    drawHover(camera);
  }

  function drawBackdrop(width, height) {
    const gradient = ctx.createRadialGradient(
      width * 0.52, height * 0.45, 20,
      width * 0.52, height * 0.45, Math.max(width, height) * 0.72,
    );
    gradient.addColorStop(0, "rgba(22,43,46,.30)");
    gradient.addColorStop(0.42, "rgba(8,15,20,.18)");
    gradient.addColorStop(1, "rgba(2,5,8,.46)");
    ctx.fillStyle = gradient;
    ctx.fillRect(0, 0, width, height);

    const horizon = ctx.createLinearGradient(0, height * 0.55, 0, height);
    horizon.addColorStop(0, "rgba(5,11,14,0)");
    horizon.addColorStop(1, "rgba(1,4,6,.32)");
    ctx.fillStyle = horizon;
    ctx.fillRect(0, 0, width, height);
  }

  function drawTable(camera) {
    const table = state.data.table;
    drawBox(table, hexToRgb("#121b22"), {
      alpha: 0.74,
      stroke: "rgba(70,101,110,.16)",
    });
    const z = table.max.z - 0.02;
    ctx.save();
    ctx.lineWidth = 0.65;
    for (let x = -120; x <= 120; x += 20) {
      drawLine(
        camera.project({ x, y: table.min.y, z }),
        camera.project({ x, y: table.max.y, z }),
        "rgba(89,139,145,.09)",
      );
    }
    for (let y = -60; y <= 60; y += 20) {
      drawLine(
        camera.project({ x: table.min.x, y, z }),
        camera.project({ x: table.max.x, y, z }),
        "rgba(89,139,145,.08)",
      );
    }
    ctx.restore();
  }

  function drawWorkpiece(camera) {
    const wp = state.data.workpiece;
    const body = {
      min: wp.min,
      max: { x: wp.max.x, y: wp.max.y, z: 28.92 },
    };
    drawBox(body, hexToRgb("#1b2a32"), {
      alpha: 0.98,
      stroke: "rgba(4,9,12,.7)",
    });

    const edgeY = wp.min.y + 1.5;
    drawLine(
      camera.project({ x: wp.min.x + 2, y: edgeY, z: 28.93 }),
      camera.project({ x: wp.max.x - 2, y: edgeY, z: 28.93 }),
      "rgba(76,119,126,.38)",
      0.8,
    );
  }

  function drawSurface(camera) {
    const surface = state.data.surface;
    const nx = surface.nx;
    const ny = surface.ny;
    const projected = surface.vertices.map((v) => camera.project(v));
    const forward = paletteColor("forward");
    const reverse = paletteColor("reverse");
    const base = { r: 28, g: 39, b: 46 };
    const light = { x: -0.38, y: -0.52, z: 0.76 };
    const shadeOn = state.layers.shade;

    for (let iy = 0; iy < ny - 1; iy++) {
      for (let ix = 0; ix < nx - 1; ix++) {
        const i0 = iy * nx + ix;
        const i1 = i0 + 1;
        const i2 = i0 + nx + 1;
        const i3 = i0 + nx;
        const v0 = surface.vertices[i0];
        const v1 = surface.vertices[i1];
        const v2 = surface.vertices[i2];
        const v3 = surface.vertices[i3];
        const engaged = (v0.engaged + v1.engaged + v2.engaged + v3.engaged) / 4;
        let dirSum = v0.cutDir + v1.cutDir + v2.cutDir + v3.cutDir;
        const nX = (v0.nx + v1.nx + v2.nx + v3.nx) / 4;
        const nY = (v0.ny + v1.ny + v2.ny + v3.ny) / 4;
        const nZ = (v0.nz + v1.nz + v2.nz + v3.nz) / 4;
        const nLen = Math.max(0.001, Math.hypot(nX, nY, nZ));
        const dot = (nX / nLen) * light.x + (nY / nLen) * light.y + (nZ / nLen) * light.z;
        let rgb = shadeRgb(base, 0.66 + Math.max(0, dot) * 0.44);
        if (shadeOn && engaged > 0.03 && dirSum !== 0) {
          const target = dirSum > 0 ? forward : reverse;
          rgb = mixRgb(rgb, target, Math.min(0.84, 0.18 + engaged * 0.68));
        }
        withDrawPolygon(
          [projected[i0], projected[i1], projected[i2], projected[i3]],
          rgba(rgb, 0.98),
          "rgba(5,12,15,.28)",
          0.55,
        );
      }
    }

    ctx.save();
    ctx.lineWidth = 0.65;
    for (let iy = 0; iy < ny; iy += 3) {
      ctx.beginPath();
      for (let ix = 0; ix < nx; ix++) {
        const p = projected[iy * nx + ix];
        if (ix === 0) ctx.moveTo(p.x, p.y);
        else ctx.lineTo(p.x, p.y);
      }
      ctx.strokeStyle = "rgba(143,193,193,.055)";
      ctx.stroke();
    }
    for (let ix = 0; ix < nx; ix += 5) {
      ctx.beginPath();
      for (let iy = 0; iy < ny; iy++) {
        const p = projected[iy * nx + ix];
        if (iy === 0) ctx.moveTo(p.x, p.y);
        else ctx.lineTo(p.x, p.y);
      }
      ctx.strokeStyle = "rgba(143,193,193,.045)";
      ctx.stroke();
    }
    ctx.restore();
  }

  function drawGougePatches(camera) {
    const danger = paletteColor("gouge");
    for (const gouge of state.data.gouges) {
      const circle = [];
      for (let i = 0; i < 22; i++) {
        const angle = (Math.PI * 2 * i) / 22;
        circle.push(camera.project({
          x: gouge.x + Math.cos(angle) * gouge.radius,
          y: gouge.y + Math.sin(angle) * gouge.radius,
          z: gouge.z + 0.08,
        }));
      }
      withDrawPolygon(circle, rgba(danger, 0.16), rgba(danger, 0.55), 0.8);
      for (let ring = 1; ring <= 2; ring++) {
        const inner = [];
        const radius = gouge.radius * (0.38 + ring * 0.2);
        for (let i = 0; i < 18; i++) {
          const angle = (Math.PI * 2 * i) / 18;
          inner.push(camera.project({
            x: gouge.x + Math.cos(angle) * radius,
            y: gouge.y + Math.sin(angle) * radius,
            z: gouge.z + 0.12,
          }));
        }
        withDrawPolygon(inner, null, `rgba(255,77,109,${0.09 + ring * 0.06})`, 0.6);
      }
    }
  }

  function drawFixtures(camera) {
    const fixtureBase = { r: 50, g: 47, b: 43 };
    const edgeRgb = { r: 157, g: 122, b: 83 };
    for (const fixture of state.data.fixtures) {
      const faces = drawBox(fixture.box, fixtureBase, {
        alpha: 0.97,
        stroke: "rgba(6,10,12,.62)",
      });
      const top = faces.find((face) => face.kind === "top");
      if (top) {
        const [a, b, c, d] = top.projected;
        ctx.save();
        ctx.lineWidth = 0.65;
        for (let i = 1; i <= 5; i++) {
          const t = i / 6;
          const p1 = lerpPoint(a, b, t);
          const p2 = lerpPoint(d, c, t);
          drawLine(p1, p2, "rgba(196,156,113,.16)");
        }
        ctx.restore();
        const center = averagePoints(top.projected);
        const topZ = fixture.box.max.z;
        for (const [bx, by] of [
          [fixture.box.min.x + 6, fixture.box.min.y + 6],
          [fixture.box.max.x - 6, fixture.box.max.y - 6],
        ]) {
          const p = camera.project({ x: bx, y: by, z: topZ + 0.2 });
          ctx.beginPath();
          ctx.arc(p.x, p.y, 2.5, 0, Math.PI * 2);
          ctx.strokeStyle = "rgba(225,196,159,.42)";
          ctx.lineWidth = 1;
          ctx.stroke();
          ctx.fillStyle = "rgba(11,15,17,.65)";
          ctx.fill();
        }
        const clearanceZ = topZ + state.data.tool.radius + state.data.tool.clearance;
        drawFixtureEnvelope(camera, fixture.box, clearanceZ);
        ctx.fillStyle = "rgba(213,172,127,.55)";
        ctx.font = "500 7px Consolas, monospace";
        ctx.textAlign = "center";
        ctx.fillText(fixture.name.replace("FIXTURE ", "FIX · "), center.x, center.y + 2);
      }
    }
  }

  function drawFixtureEnvelope(camera, box, z) {
    const expand = 2.5;
    const min = { x: box.min.x - expand, y: box.min.y - expand };
    const max = { x: box.max.x + expand, y: box.max.y + expand };
    const a = camera.project({ x: min.x, y: min.y, z });
    const b = camera.project({ x: max.x, y: min.y, z });
    const c = camera.project({ x: max.x, y: max.y, z });
    const d = camera.project({ x: min.x, y: max.y, z });
    ctx.save();
    ctx.setLineDash([3, 4]);
    ctx.lineWidth = 0.8;
    ctx.strokeStyle = "rgba(50,224,196,.22)";
    for (const [p1, p2] of [[a, b], [b, c], [c, d], [d, a]]) {
      ctx.beginPath();
      ctx.moveTo(p1.x, p1.y);
      ctx.lineTo(p2.x, p2.y);
      ctx.stroke();
    }
    for (const [x, y] of [[min.x, min.y], [max.x, min.y], [max.x, max.y], [min.x, max.y]]) {
      const low = camera.project({ x, y, z: box.max.z + 0.4 });
      const high = camera.project({ x, y, z });
      ctx.beginPath();
      ctx.moveTo(low.x, low.y);
      ctx.lineTo(high.x, high.y);
      ctx.stroke();
    }
    ctx.restore();
  }

  function lerpPoint(a, b, t) {
    return { x: a.x + (b.x - a.x) * t, y: a.y + (b.y - a.y) * t };
  }

  function averagePoints(points) {
    return {
      x: points.reduce((sum, p) => sum + p.x, 0) / points.length,
      y: points.reduce((sum, p) => sum + p.y, 0) / points.length,
    };
  }

  function prepareGeometry() {
    const path = state.data.path;
    state.tangents = path.map((point, i) => {
      let a = path[Math.max(0, i - 1)];
      let b = path[Math.min(path.length - 1, i + 1)];
      let dx = b.x - a.x;
      let dy = b.y - a.y;
      let length = Math.hypot(dx, dy);
      if (length > 0.001) return { x: dx / length, y: dy / length };
      for (let back = i - 1; back >= Math.max(0, i - 8); back--) {
        dx = path[back + 1].x - path[back].x;
        dy = path[back + 1].y - path[back].y;
        length = Math.hypot(dx, dy);
        if (length > 0.001) return { x: dx / length, y: dy / length };
      }
      return { x: 1, y: 0 };
    });
    state.maxDistance = Math.max(1, path[path.length - 1].s);
  }

  function tangentAt(index) {
    return state.tangents[Math.max(0, Math.min(state.tangents.length - 1, index))];
  }

  function interpolatePath(a, b, f) {
    return {
      x: a.x + (b.x - a.x) * f,
      y: a.y + (b.y - a.y) * f,
      z: a.z + (b.z - a.z) * f,
      ax: a.ax + (b.ax - a.ax) * f,
      ay: a.ay + (b.ay - a.ay) * f,
      az: a.az + (b.az - a.az) * f,
      s: a.s + (b.s - a.s) * f,
      pass: a.pass,
      cutDir: a.cutDir,
      rapid: a.rapid,
      gouge: a.gouge,
    };
  }

  function pointAtProgress(progress) {
    const path = state.data.path;
    if (progress >= 0.9999) return null;
    const target = state.maxDistance * Math.max(0, progress);
    let low = 0;
    let high = path.length - 1;
    while (low < high) {
      const mid = Math.floor((low + high) / 2);
      if (path[mid].s < target) low = mid + 1;
      else high = mid;
    }
    if (low === 0) return path[0];
    const a = path[low - 1];
    const b = path[low];
    const span = b.s - a.s;
    return interpolatePath(a, b, span > 0 ? (target - a.s) / span : 0);
  }

  function bandPoint(point, tangent, camera) {
    const half = state.data.tool.ribbonWidth / 2;
    return {
      left: camera.project({
        x: point.x - tangent.y * half,
        y: point.y + tangent.x * half,
        z: point.z + 0.78,
      }),
      right: camera.project({
        x: point.x + tangent.y * half,
        y: point.y - tangent.x * half,
        z: point.z + 0.78,
      }),
    };
  }

  function drawRibbon(camera) {
    const path = state.data.path;
    const limit = state.maxDistance * state.progress;
    for (let i = 1; i < path.length; i++) {
      const prev = path[i - 1];
      if (prev.s > limit) break;
      const curr = path[i];
      const segmentLength = curr.s - prev.s;
      const f = segmentLength > 0 ? Math.min(1, (limit - prev.s) / segmentLength) : 1;
      const end = f < 1 ? interpolatePath(prev, curr, f) : curr;
      const tangentA = tangentAt(i - 1);
      const tangentB = tangentAt(i);
      const a = bandPoint(prev, tangentA, camera);
      const b = bandPoint(end, tangentB, camera);
      const shadowOffset = 2.2;
      const shadow = [
        { x: a.left.x, y: a.left.y + shadowOffset },
        { x: a.right.x, y: a.right.y + shadowOffset },
        { x: b.right.x, y: b.right.y + shadowOffset },
        { x: b.left.x, y: b.left.y + shadowOffset },
      ];
      withDrawPolygon(shadow, "rgba(0,4,6,.22)", null, 0);

      const color = pathColor(prev);
      const alpha = prev.rapid ? 0.16 : 0.72;
      withDrawPolygon(
        [a.left, a.right, b.right, b.left],
        rgba(color, alpha),
        prev.rapid ? "rgba(111,132,143,.18)" : "rgba(4,11,14,.32)",
        0.55,
      );
    }

    for (let i = 1; i < path.length; i++) {
      const prev = path[i - 1];
      if (prev.s > limit) break;
      const curr = path[i];
      const segmentLength = curr.s - prev.s;
      const f = segmentLength > 0 ? Math.min(1, (limit - prev.s) / segmentLength) : 1;
      const end = f < 1 ? interpolatePath(prev, curr, f) : curr;
      const a = camera.project({ x: prev.x, y: prev.y, z: prev.z + 0.8 });
      const b = camera.project({ x: end.x, y: end.y, z: end.z + 0.8 });
      const color = pathColor(prev);
      drawLine(
        a, b,
        rgba(color, prev.rapid ? 0.42 : 0.82),
        prev.rapid ? 0.8 : 1.15,
        prev.rapid ? [2.5, 3.5] : [],
      );
    }

    for (let i = 8; i < path.length; i += 12) {
      const point = path[i];
      if (point.s > limit || point.rapid) continue;
      const tangent = tangentAt(i);
      const base = camera.project({ x: point.x, y: point.y, z: point.z + 1.1 });
      const ahead = camera.project({
        x: point.x + tangent.x * 4.5,
        y: point.y + tangent.y * 4.5,
        z: point.z + 1.1,
      });
      const dx = ahead.x - base.x;
      const dy = ahead.y - base.y;
      const len = Math.max(1, Math.hypot(dx, dy));
      const ux = dx / len;
      const uy = dy / len;
      const px = -uy;
      const py = ux;
      ctx.beginPath();
      ctx.moveTo(base.x - ux * 1 + px * 3.2, base.y - uy * 1 + py * 3.2);
      ctx.lineTo(base.x + ux * 3.4, base.y + uy * 3.4);
      ctx.lineTo(base.x - ux * 1 - px * 3.2, base.y - uy * 1 - py * 3.2);
      ctx.strokeStyle = rgba(pathColor(point), 0.72);
      ctx.lineWidth = 1.15;
      ctx.stroke();
    }

    if (state.hoverIndex >= 0 && !state.dragging) {
      const point = path[state.hoverIndex];
      const p = camera.project({ x: point.x, y: point.y, z: point.z + 1.1 });
      ctx.beginPath();
      ctx.arc(p.x, p.y, 5.5, 0, Math.PI * 2);
      ctx.strokeStyle = "rgba(255,255,255,.75)";
      ctx.lineWidth = 1;
      ctx.stroke();
    }

  }

  function drawAxes(camera) {
    const path = state.data.path;
    const limit = state.maxDistance * state.progress;
    const axisRgb = paletteColor("axis");
    for (let i = 0; i < path.length; i += 9) {
      const point = path[i];
      if (point.s > limit) break;
      const base = camera.project({ x: point.x, y: point.y, z: point.z + 0.65 });
      const tip = camera.project({
        x: point.x + point.ax * 7,
        y: point.y + point.ay * 7,
        z: point.z + point.az * 7,
      });
      const dx = tip.x - base.x;
      const dy = tip.y - base.y;
      const length = Math.hypot(dx, dy);
      if (length < 4) continue;
      const ux = dx / length;
      const uy = dy / length;
      const px = -uy;
      const py = ux;
      drawLine(base, tip, rgba(axisRgb, 0.56), 0.85);
      ctx.beginPath();
      ctx.moveTo(tip.x, tip.y);
      ctx.lineTo(tip.x - ux * 4.2 + px * 2.1, tip.y - uy * 4.2 + py * 2.1);
      ctx.lineTo(tip.x - ux * 4.2 - px * 2.1, tip.y - uy * 4.2 - py * 2.1);
      ctx.closePath();
      ctx.fillStyle = rgba(axisRgb, 0.62);
      ctx.fill();
      ctx.beginPath();
      ctx.arc(base.x, base.y, 1.15, 0, Math.PI * 2);
      ctx.fillStyle = rgba(axisRgb, 0.5);
      ctx.fill();
    }
  }

  function drawPathHead(camera) {
    const point = pointAtProgress(state.progress);
    if (!point) return;
    const tip = camera.project({ x: point.x, y: point.y, z: point.z + 0.95 });
    const top = camera.project({
      x: point.x + point.ax * 24,
      y: point.y + point.ay * 24,
      z: point.z + point.az * 24,
    });
    const dx = top.x - tip.x;
    const dy = top.y - tip.y;
    const length = Math.max(1, Math.hypot(dx, dy));
    const ux = dx / length;
    const uy = dy / length;
    const px = -uy;
    const py = ux;
    ctx.beginPath();
    ctx.moveTo(tip.x + px * 2.4, tip.y + py * 2.4);
    ctx.lineTo(top.x + px * 5.8, top.y + py * 5.8);
    ctx.lineTo(top.x - px * 5.8, top.y - py * 5.8);
    ctx.lineTo(tip.x - px * 2.4, tip.y - py * 2.4);
    ctx.closePath();
    const gradient = ctx.createLinearGradient(tip.x, tip.y, top.x, top.y);
    gradient.addColorStop(0, "rgba(244,209,138,.16)");
    gradient.addColorStop(0.5, "rgba(244,209,138,.62)");
    gradient.addColorStop(1, "rgba(225,185,116,.22)");
    ctx.fillStyle = gradient;
    ctx.fill();
    ctx.strokeStyle = "rgba(255,229,169,.64)";
    ctx.lineWidth = 0.7;
    ctx.stroke();
    ctx.beginPath();
    ctx.arc(tip.x, tip.y, 3.2, 0, Math.PI * 2);
    ctx.fillStyle = "rgba(13,26,27,.9)";
    ctx.fill();
    ctx.strokeStyle = rgba(paletteColor("axis"), 0.9);
    ctx.stroke();
  }

  function drawSharpTurns(camera) {
    const path = state.data.path;
    const danger = paletteColor("gouge");
    for (const turn of state.data.sharpTurns) {
      for (let i = Math.max(1, turn.index - 5); i < Math.min(path.length, turn.index + 6); i++) {
        const a = camera.project({ x: path[i - 1].x, y: path[i - 1].y, z: path[i - 1].z + 1 });
        const b = camera.project({ x: path[i].x, y: path[i].y, z: path[i].z + 1 });
        drawLine(a, b, rgba(danger, 0.14), 7);
        drawLine(a, b, rgba(danger, 0.72), 1.1);
      }

      const p = camera.project({ x: turn.x, y: turn.y, z: turn.z + 2.1 });
      ctx.save();
      ctx.strokeStyle = "rgba(255,90,112,.24)";
      ctx.lineWidth = 7;
      ctx.beginPath();
      ctx.arc(p.x, p.y, 10, -0.25, Math.PI * 1.55);
      ctx.stroke();
      ctx.strokeStyle = "rgba(255,90,112,.82)";
      ctx.lineWidth = 1.2;
      ctx.beginPath();
      ctx.arc(p.x, p.y, 10, -0.25, Math.PI * 1.55);
      ctx.stroke();
      ctx.setLineDash([2, 4]);
      ctx.strokeStyle = "rgba(255,90,112,.38)";
      ctx.beginPath();
      ctx.arc(p.x, p.y, 15, 0, Math.PI * 2);
      ctx.stroke();
      ctx.restore();

      const flagY = p.y - 36;
      ctx.beginPath();
      ctx.moveTo(p.x, p.y - 11);
      ctx.lineTo(p.x, flagY + 8);
      ctx.strokeStyle = "rgba(255,90,112,.48)";
      ctx.lineWidth = 0.9;
      ctx.stroke();
      ctx.beginPath();
      ctx.moveTo(p.x, flagY - 4);
      ctx.lineTo(p.x + 7, flagY + 3);
      ctx.lineTo(p.x, flagY + 10);
      ctx.lineTo(p.x - 7, flagY + 3);
      ctx.closePath();
      ctx.fillStyle = "rgba(255,90,112,.95)";
      ctx.fill();
      ctx.strokeStyle = "rgba(255,208,211,.6)";
      ctx.stroke();

      state.callouts.push({
        anchor: { x: p.x, y: flagY - 4 },
        text: `急转 ${fmt(turn.angle, 1)}° · R${fmt(turn.radius, 1)}`,
        color: "255,90,112",
      });
    }
  }

  function drawGougePins(camera) {
    const danger = paletteColor("gouge");
    for (const gouge of state.data.gouges) {
      const base = camera.project({
        x: gouge.x,
        y: gouge.y,
        z: surfaceHeightAt(gouge.x, gouge.y) + 0.3,
      });
      const topY = base.y - 21;
      ctx.beginPath();
      ctx.moveTo(base.x, base.y - 3);
      ctx.lineTo(base.x, topY + 5);
      ctx.strokeStyle = "rgba(255,77,109,.6)";
      ctx.lineWidth = 0.9;
      ctx.stroke();
      ctx.beginPath();
      ctx.moveTo(base.x, topY);
      ctx.lineTo(base.x + 4.5, topY + 4.5);
      ctx.lineTo(base.x, topY + 9);
      ctx.lineTo(base.x - 4.5, topY + 4.5);
      ctx.closePath();
      ctx.fillStyle = rgba(danger, 0.95);
      ctx.fill();
      ctx.strokeStyle = "rgba(255,200,207,.6)";
      ctx.stroke();
      const crossSize = 6;
      drawLine(
        { x: base.x - crossSize, y: base.y },
        { x: base.x + crossSize, y: base.y },
        "rgba(255,77,109,.75)",
        1,
      );
      drawLine(
        { x: base.x, y: base.y - crossSize },
        { x: base.x, y: base.y + crossSize },
        "rgba(255,77,109,.75)",
        1,
      );
      state.callouts.push({
        anchor: { x: base.x, y: topY },
        text: `过切 −${fmt(gouge.depth, 2)} mm`,
        color: "255,77,109",
      });
    }
  }

  function surfaceHeightAt(x, y) {
    const surface = state.data.surface;
    const nx = surface.nx;
    const ny = surface.ny;
    const fx = (x + 104.5) / 209 * (nx - 1);
    const fy = (y + 55.5) / 111 * (ny - 1);
    const ix = Math.max(0, Math.min(nx - 2, Math.floor(fx)));
    const iy = Math.max(0, Math.min(ny - 2, Math.floor(fy)));
    const tx = Math.max(0, Math.min(1, fx - ix));
    const ty = Math.max(0, Math.min(1, fy - iy));
    const v00 = surface.vertices[iy * nx + ix];
    const v10 = surface.vertices[iy * nx + ix + 1];
    const v01 = surface.vertices[(iy + 1) * nx + ix];
    const v11 = surface.vertices[(iy + 1) * nx + ix + 1];
    return (v00.z * (1 - tx) + v10.z * tx) * (1 - ty) +
      (v01.z * (1 - tx) + v11.z * tx) * ty;
  }

  function drawCallouts() {
    if (!state.callouts || state.callouts.length === 0) return;
    const placed = [];
    const canvasRect = canvas.getBoundingClientRect();
    for (const item of state.callouts) {
      ctx.font = "500 9px Consolas, monospace";
      const textWidth = ctx.measureText(item.text).width;
      const width = textWidth + 18;
      const height = 24;
      let x = item.anchor.x + 15;
      if (x + width > canvasRect.width - 10) x = item.anchor.x - width - 15;
      let y = item.anchor.y - 34;
      y = Math.max(52, Math.min(canvasRect.height - height - 12, y));
      while (placed.some((rect) => intersects({ x, y, width, height }, rect))) {
        y += height + 5;
      }
      placed.push({ x, y, width, height });
      const anchor = item.anchor;
      const attachX = x > anchor.x ? x : x + width;
      const attachY = y + height / 2;
      ctx.save();
      ctx.beginPath();
      ctx.moveTo(anchor.x, anchor.y);
      ctx.lineTo(attachX, attachY);
      ctx.strokeStyle = `rgba(${item.color},.45)`;
      ctx.lineWidth = 0.8;
      ctx.stroke();
      ctx.beginPath();
      ctx.roundRect(x, y, width, height, 2);
      ctx.fillStyle = "rgba(5,11,15,.94)";
      ctx.fill();
      ctx.strokeStyle = `rgba(${item.color},.55)`;
      ctx.lineWidth = 0.8;
      ctx.stroke();
      ctx.fillStyle = `rgb(${item.color})`;
      ctx.fillRect(x, y, 2, height);
      ctx.fillStyle = "#e8f0f2";
      ctx.textBaseline = "middle";
      ctx.fillText(item.text, x + 10, y + height / 2 + 0.5);
      ctx.restore();
    }
  }

  function intersects(a, b) {
    return !(a.x + a.width < b.x || b.x + b.width < a.x ||
      a.y + a.height < b.y || b.y + b.height < a.y);
  }

  function drawHover(camera) {
    if (state.hoverIndex >= 0 && !state.dragging) {
      const point = state.data.path[state.hoverIndex];
      updateTooltip(point);
    } else if (!tooltip.hidden) {
      tooltip.hidden = true;
    }
  }

  function updateTooltip(point) {
    const direction = point.rapid
      ? '<span class="tt-dir rapid">RAPID</span>'
      : `<span class="tt-dir ${point.cutDir > 0 ? "forward" : "reverse"}">${point.cutDir > 0 ? "+X 正向" : "−X 反向"}</span>`;
    const tilt = Math.acos(Math.min(1, point.az)) * 180 / Math.PI;
    tooltip.innerHTML = `
      <strong><span>PASS ${String(point.pass + 1).padStart(2, "0")}</span>${direction}</strong>
      <div>刀轴倾角 ${fmt(tilt, 1)}° · Z ${fmt(point.z, 1)} mm</div>
      <div>夹具净空 ${point.clearance >= 0 ? "+" : ""}${fmt(point.clearance, 2)} mm</div>`;
    tooltip.hidden = false;
    const frameRect = frame.getBoundingClientRect();
    const x = Math.min(frameRect.width - 170, state.pointer.x + 16);
    const y = Math.min(frameRect.height - 72, state.pointer.y + 16);
    tooltip.style.left = `${Math.max(8, x)}px`;
    tooltip.style.top = `${Math.max(48, y)}px`;
  }
  function bindEvents() {
    window.addEventListener("resize", resizeCanvas);
    if ("ResizeObserver" in window) {
      new ResizeObserver(resizeCanvas).observe(frame);
    }

    document.getElementById("reset-view").addEventListener("click", resetView);
    document.getElementById("focus-risk").addEventListener("click", focusRisk);
    document.getElementById("play-button").addEventListener("click", togglePlayback);
    document.getElementById("export-json").addEventListener("click", exportJSON);

    document.querySelectorAll("[data-layer]").forEach((button) => {
      button.addEventListener("click", () => {
        const layer = button.dataset.layer;
        state.layers[layer] = !state.layers[layer];
        button.classList.toggle("is-on", state.layers[layer]);
        button.classList.toggle("is-off", !state.layers[layer]);
        requestDraw();
      });
    });

    canvas.addEventListener("pointerdown", onPointerDown);
    canvas.addEventListener("pointermove", onPointerMove);
    canvas.addEventListener("pointerup", onPointerUp);
    canvas.addEventListener("pointercancel", onPointerUp);
    canvas.addEventListener("pointerleave", onPointerLeave);
    canvas.addEventListener("wheel", onWheel, { passive: false });
    canvas.addEventListener("dblclick", resetView);

    timeline.addEventListener("pointerdown", startScrub);
    timeline.addEventListener("pointermove", moveScrub);
    timeline.addEventListener("pointerup", stopScrub);
    timeline.addEventListener("pointercancel", stopScrub);

    window.addEventListener("keydown", (event) => {
      if (event.target instanceof HTMLInputElement || event.target instanceof HTMLTextAreaElement) return;
      if (event.code === "Space") {
        event.preventDefault();
        togglePlayback();
      } else if (event.key === "r" || event.key === "R") {
        resetView();
      } else if (event.key === "f" || event.key === "F") {
        focusRisk();
      }
    });
  }

  function canvasPoint(event) {
    const rect = canvas.getBoundingClientRect();
    return { x: event.clientX - rect.left, y: event.clientY - rect.top };
  }

  function onPointerDown(event) {
    if (!state.data) return;
    canvas.setPointerCapture(event.pointerId);
    state.dragging = true;
    state.dragStart = {
      x: event.clientX,
      y: event.clientY,
      yaw: state.view.yaw,
      pitch: state.view.pitch,
    };
    canvas.classList.add("is-dragging");
    state.hoverIndex = -1;
    tooltip.hidden = true;
    requestDraw();
  }

  function onPointerMove(event) {
    if (!state.data) return;
    const pointer = canvasPoint(event);
    state.pointer = pointer;
    if (state.dragging && state.dragStart) {
      const dx = event.clientX - state.dragStart.x;
      const dy = event.clientY - state.dragStart.y;
      state.view.yaw = state.dragStart.yaw + dx * 0.0058;
      state.view.pitch = clamp(state.dragStart.pitch + dy * 0.0042, 0.12, 1.05);
      invalidateCamera();
      requestDraw();
      return;
    }
    const index = nearestPathIndex(pointer);
    if (index !== state.hoverIndex) {
      state.hoverIndex = index;
      requestDraw();
    } else if (index >= 0) {
      updateTooltip(state.data.path[index]);
    }
  }

  function onPointerUp(event) {
    if (!state.dragging) return;
    state.dragging = false;
    state.dragStart = null;
    canvas.classList.remove("is-dragging");
    if (canvas.hasPointerCapture(event.pointerId)) {
      canvas.releasePointerCapture(event.pointerId);
    }
    requestDraw();
  }

  function onPointerLeave(event) {
    if (state.dragging) return;
    state.hoverIndex = -1;
    tooltip.hidden = true;
    requestDraw();
  }

  function onWheel(event) {
    event.preventDefault();
    const factor = Math.exp(-event.deltaY * 0.0011);
    state.view.zoom = clamp(state.view.zoom * factor, 0.55, 3.2);
    invalidateCamera();
    requestDraw();
  }

  function nearestPathIndex(pointer) {
    const camera = getCamera();
    let best = -1;
    let bestDistance = 13;
    const limit = state.maxDistance * state.progress;
    for (let i = 0; i < state.data.path.length; i += 2) {
      const point = state.data.path[i];
      if (point.s > limit) break;
      const p = camera.project({ x: point.x, y: point.y, z: point.z + 0.8 });
      const distance = Math.hypot(p.x - pointer.x, p.y - pointer.y);
      if (distance < bestDistance) {
        bestDistance = distance;
        best = i;
      }
    }
    return best;
  }

  function resetView() {
    state.view.yaw = -0.62;
    state.view.pitch = 0.52;
    state.view.zoom = 1;
    state.view.panX = 0;
    state.view.panY = 0;
    state.hoverIndex = -1;
    invalidateCamera();
    requestDraw();
  }

  function focusRisk() {
    if (!state.data || state.data.sharpTurns.length === 0) return;
    const turn = state.data.sharpTurns[0];
    const rect = canvas.getBoundingClientRect();
    state.view.zoom = Math.max(1.4, state.view.zoom);
    state.view.panX = 0;
    state.view.panY = 0;
    const noPan = buildCamera(rect.width, rect.height, false);
    const projected = noPan.project({ x: turn.x, y: turn.y, z: turn.z + 2 });
    state.view.panX = rect.width * 0.54 - projected.x;
    state.view.panY = rect.height * 0.49 - projected.y;
    state.progress = 1;
    state.playing = false;
    document.getElementById("play-button").classList.remove("is-playing");
    updateTimeline();
    invalidateCamera();
    requestDraw();
  }

  function startScrub(event) {
    if (!state.data) return;
    timeline.setPointerCapture(event.pointerId);
    state.scrubbing = true;
    if (state.playing) {
      state.playing = false;
      document.getElementById("play-button").classList.remove("is-playing");
    }
    scrubTo(event);
  }

  function moveScrub(event) {
    if (state.scrubbing) scrubTo(event);
  }

  function stopScrub(event) {
    state.scrubbing = false;
    if (timeline.hasPointerCapture(event.pointerId)) {
      timeline.releasePointerCapture(event.pointerId);
    }
  }

  function scrubTo(event) {
    const rect = timeline.getBoundingClientRect();
    const progress = clamp((event.clientX - rect.left) / rect.width, 0, 1);
    setProgress(progress);
  }

  function setProgress(progress) {
    state.progress = clamp(progress, 0, 1);
    updateTimeline();
    requestDraw();
  }

  function updateTimeline() {
    const percent = Math.round(state.progress * 100);
    document.getElementById("timeline-fill").style.width = `${state.progress * 100}%`;
    document.getElementById("timeline-head").style.left = `${state.progress * 100}%`;
    const label = document.getElementById("progress-label");
    label.textContent = state.progress >= 0.999
      ? "100% · 完整轨迹"
      : `${percent}% · ${state.playing ? "回放中" : "已暂停"}`;
    const point = pointAtProgress(state.progress);
    const pass = point ? point.pass + 1 : state.data.stats.passCount;
    document.getElementById("pass-label").textContent =
      `PASS ${String(pass).padStart(2, "0")} / ${String(state.data.stats.passCount).padStart(2, "0")}`;
    document.getElementById("playback-time").textContent =
      `${formatTime(playbackSeconds(state.progress))} / ${formatTime(playbackSeconds(1))}`;
  }

  function togglePlayback() {
    if (!state.data) return;
    if (state.playing) {
      state.playing = false;
      document.getElementById("play-button").classList.remove("is-playing");
      updateTimeline();
      return;
    }
    if (state.progress >= 0.999) state.progress = 0;
    state.playFrom = state.progress;
    state.playStarted = performance.now();
    state.playing = true;
    document.getElementById("play-button").classList.add("is-playing");
    updateTimeline();
    requestAnimationFrame(playTick);
  }

  function playTick(now) {
    if (!state.playing) return;
    const elapsed = (now - state.playStarted) / 1000;
    const progress = state.playFrom + elapsed / playbackSeconds(1);
    if (progress >= 1) {
      state.progress = 1;
      state.playing = false;
      document.getElementById("play-button").classList.remove("is-playing");
    } else {
      state.progress = progress;
    }
    updateTimeline();
    requestDraw();
    if (state.playing) requestAnimationFrame(playTick);
  }

  function exportJSON() {
    if (!state.data) return;
    const blob = new Blob([JSON.stringify(state.data, null, 2)], { type: "application/json" });
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = "five-axis-toolpath-report.json";
    document.body.appendChild(link);
    link.click();
    link.remove();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  }

  function clamp(value, min, max) {
    return Math.max(min, Math.min(max, value));
  }

  boot();
})();
