const state = {
  meta: null,
  zoom: 3.6,
  cx: 0.545,
  cy: 0.455,
  showHotspots: true,
  pending: 0,
  lastError: false,
};

const modes = ["mip", "depth", "volume"];
const overviewSize = 620;
const detailSize = 420;
const statusElement = document.querySelector("#status");
const zoomControl = document.querySelector("#zoomControl");
const hotspotToggle = document.querySelector("#hotspotToggle");

function clamp(value, low, high) {
  return Math.min(high, Math.max(low, value));
}

function clampCenter(value, zoom) {
  const half = 0.5 / zoom;
  return clamp(value, half, 1 - half);
}

function formatMicrons(value) {
  if (value >= 10) return `${Math.round(value)} µm`;
  if (value >= 1) return `${value.toFixed(value >= 5 ? 0 : 1)} µm`;
  return `${value.toFixed(2)} µm`;
}

function niceScale(maxValue) {
  const exponent = Math.floor(Math.log10(maxValue));
  const unit = Math.pow(10, exponent);
  const fraction = maxValue / unit;
  if (fraction >= 5) return 5 * unit;
  if (fraction >= 2) return 2 * unit;
  return unit;
}

function setBusy(delta, failed = false) {
  if (failed) state.lastError = true;
  state.pending = Math.max(0, state.pending + delta);
  statusElement.classList.toggle("busy", state.pending > 0);
  if (state.pending > 0) {
    statusElement.innerHTML = "<i></i> 正在合成";
  } else if (state.lastError) {
    statusElement.innerHTML = "<i></i> 部分渲染失败";
  } else {
    statusElement.innerHTML = "<i></i> 数据就绪";
  }
}

function renderURL(mode, size, zoom, cx, cy) {
  const params = new URLSearchParams({
    mode,
    size: String(size),
    zoom: zoom.toFixed(4),
    cx: cx.toFixed(5),
    cy: cy.toFixed(5),
  });
  return `/api/render?${params.toString()}`;
}

function loadFrame(frame, url) {
  const image = frame.querySelector("img");
  frame._request = (frame._request || 0) + 1;
  const request = frame._request;
  frame.classList.add("is-loading");
  setBusy(1);

  const preload = new Image();
  preload.onload = () => {
    if (frame._request !== request) {
      setBusy(-1);
      return;
    }
    image.src = url;
    frame.classList.add("ready");
    frame.classList.remove("is-loading");
    setBusy(-1);
  };
  preload.onerror = () => {
    if (frame._request !== request) {
      setBusy(-1);
      return;
    }
    frame.classList.remove("is-loading");
    setBusy(-1, true);
  };
  preload.src = url;
}

function framesFor(group) {
  return [...document.querySelectorAll(`[data-view="${group}"]`)];
}

function renderOverview() {
  framesFor("overview").forEach((frame) => {
    const mode = frame.closest("[data-mode]").dataset.mode;
    loadFrame(frame, renderURL(mode, overviewSize, 1, 0.5, 0.5));
  });
}

function renderDetails() {
  framesFor("detail").forEach((frame) => {
    const mode = frame.closest("[data-mode]").dataset.mode;
    loadFrame(frame, renderURL(mode, detailSize, state.zoom, state.cx, state.cy));
  });
  updateOverlayGeometry();
}

function updateReadout() {
  const visibleField = state.meta ? state.meta.fieldWidthUm / state.zoom : 0;
  document.querySelector("#roiX").textContent = state.meta
    ? `${(state.cx * state.meta.fieldWidthUm).toFixed(1)} µm`
    : "—";
  document.querySelector("#roiY").textContent = state.meta
    ? `${(state.cy * state.meta.fieldWidthUm).toFixed(1)} µm`
    : "—";
  document.querySelector("#roiField").textContent = state.meta
    ? formatMicrons(visibleField)
    : "—";
  document.querySelector("#zoomValue").textContent = `${state.zoom.toFixed(1)}×`;
  zoomControl.value = state.zoom.toFixed(1);
  const progress = ((state.zoom - 1) / 5) * 100;
  zoomControl.style.setProperty("--range-progress", `${progress}%`);
}

function updateScaleBars() {
  if (!state.meta) return;
  document.querySelectorAll(".image-frame").forEach((frame) => {
    const isDetail = frame.dataset.view === "detail";
    const zoom = isDetail ? state.zoom : 1;
    const visibleField = state.meta.fieldWidthUm / zoom;
    const barValue = niceScale(visibleField * 0.23);
    const bar = frame.querySelector(".scale-bar");
    if (!bar) return;
    const label = bar.querySelector("b");
    const line = bar.querySelector("i");
    label.textContent = formatMicrons(barValue);
    line.style.width = `${(barValue / visibleField) * 100}%`;
  });
}

function updateFocusBoxes() {
  const half = 0.5 / state.zoom;
  document.querySelectorAll(".focus-box").forEach((box) => {
    const left = state.cx - half;
    const top = state.cy - half;
    box.style.display = "block";
    box.style.left = `${left * 100}%`;
    box.style.top = `${top * 100}%`;
    box.style.width = `${half * 200}%`;
    box.style.height = `${half * 200}%`;
  });
}

function updateHotspots() {
  if (!state.meta) return;
  const hotspots = state.meta.hotspots || [];
  document.querySelectorAll(".image-frame").forEach((frame) => {
    const layer = frame.querySelector(".hotspots");
    if (!layer) return;
    layer.replaceChildren();
    layer.classList.toggle("hidden", !state.showHotspots);
    if (!state.showHotspots) return;

    const isDetail = frame.dataset.view === "detail";
    const zoom = isDetail ? state.zoom : 1;
    const centerX = isDetail ? state.cx : 0.5;
    const centerY = isDetail ? state.cy : 0.5;
    hotspots.slice(0, 4).forEach((hotspot, index) => {
      const px = (hotspot.x - (centerX - 0.5 / zoom)) * zoom;
      const py = (hotspot.y - (centerY - 0.5 / zoom)) * zoom;
      if (px < 0.015 || px > 0.985 || py < 0.015 || py > 0.985) return;
      const marker = document.createElement("span");
      marker.className = "hotspot";
      marker.style.left = `${px * 100}%`;
      marker.style.top = `${py * 100}%`;
      marker.title = `热点 ${index + 1} · 深度 ${(hotspot.z * 100).toFixed(0)}%`;
      if (!isDetail) {
        const label = document.createElement("b");
        label.textContent = `P${index + 1}`;
        marker.append(label);
      }
      layer.append(marker);
    });
  });
}

function updateOverlayGeometry() {
  updateReadout();
  updateFocusBoxes();
  updateScaleBars();
  updateHotspots();
}

function setCenterFromPointer(event, frame) {
  const rect = frame.getBoundingClientRect();
  const localX = clamp((event.clientX - rect.left) / rect.width, 0, 1);
  const localY = clamp((event.clientY - rect.top) / rect.height, 0, 1);
  if (frame.dataset.view === "detail") {
    state.cx = state.cx + (localX - 0.5) / state.zoom;
    state.cy = state.cy + (localY - 0.5) / state.zoom;
  } else {
    state.cx = localX;
    state.cy = localY;
  }
  state.cx = clampCenter(state.cx, state.zoom);
  state.cy = clampCenter(state.cy, state.zoom);
  updateOverlayGeometry();
}

let detailTimer = 0;
function scheduleDetails(delay = 130) {
  window.clearTimeout(detailTimer);
  detailTimer = window.setTimeout(renderDetails, delay);
}

function bindViewerInteractions() {
  document.querySelectorAll(".image-frame").forEach((frame) => {
    let dragging = false;
    frame.addEventListener("pointerdown", (event) => {
      if (event.button !== 0) return;
      dragging = true;
      frame.setPointerCapture(event.pointerId);
      setCenterFromPointer(event, frame);
      scheduleDetails(180);
    });
    frame.addEventListener("pointermove", (event) => {
      if (!dragging) return;
      setCenterFromPointer(event, frame);
      scheduleDetails(180);
    });
    const finish = (event) => {
      if (!dragging) return;
      dragging = false;
      setCenterFromPointer(event, frame);
      window.clearTimeout(detailTimer);
      renderDetails();
    };
    frame.addEventListener("pointerup", finish);
    frame.addEventListener("pointercancel", () => {
      dragging = false;
    });
  });

  zoomControl.addEventListener("input", () => {
    state.zoom = Number(zoomControl.value);
    state.cx = clampCenter(state.cx, state.zoom);
    state.cy = clampCenter(state.cy, state.zoom);
    updateOverlayGeometry();
    scheduleDetails(110);
  });

  document.querySelector("#resetView").addEventListener("click", () => {
    const defaults = state.meta?.defaultView || { zoom: 3.6, x: 0.545, y: 0.455 };
    state.zoom = defaults.zoom;
    state.cx = defaults.x;
    state.cy = defaults.y;
    state.cx = clampCenter(state.cx, state.zoom);
    state.cy = clampCenter(state.cy, state.zoom);
    updateOverlayGeometry();
    renderDetails();
  });

  hotspotToggle.addEventListener("click", () => {
    state.showHotspots = !state.showHotspots;
    hotspotToggle.classList.toggle("active", state.showHotspots);
    hotspotToggle.setAttribute("aria-pressed", String(state.showHotspots));
    updateHotspots();
  });

  window.addEventListener("resize", updateOverlayGeometry);
}

function bindDialog() {
  const dialog = document.querySelector("#infoDialog");
  document.querySelector("#infoButton").addEventListener("click", () => dialog.showModal());
  document.querySelector("#closeInfo").addEventListener("click", () => dialog.close());
  dialog.addEventListener("click", (event) => {
    if (event.target === dialog) dialog.close();
  });
}

async function loadMeta() {
  const response = await fetch("/api/meta", { cache: "no-store" });
  if (!response.ok) throw new Error("metadata request failed");
  state.meta = await response.json();
  const view = state.meta.defaultView;
  state.zoom = view.zoom;
  state.cx = view.x;
  state.cy = view.y;
  state.cx = clampCenter(state.cx, state.zoom);
  state.cy = clampCenter(state.cy, state.zoom);

  document.querySelector("#stackLabel").textContent = `Z-stack · ${state.meta.depth} planes`;
  document.querySelector("#pixelSize").textContent = state.meta.pixelSizeUm.toFixed(2);
  document.querySelector("#voxelReadout").textContent =
    `${state.meta.pixelSizeUm.toFixed(2)} × ${state.meta.pixelSizeUm.toFixed(2)} × ${state.meta.zStepUm.toFixed(2)} µm`;
  const lastPlane = state.meta.depth - 1;
  document.querySelectorAll("[data-mode='mip'] .image-badge").forEach((badge) => {
    badge.textContent = `Z 0—${lastPlane}`;
  });
  document.querySelectorAll("[data-mode='volume'] .image-badge").forEach((badge) => {
    badge.textContent = `${Math.round(state.meta.depth * state.meta.zStepUm)} µm 厚`;
  });
}

async function start() {
  statusElement.innerHTML = "<i></i> 连接数据";
  bindViewerInteractions();
  bindDialog();
  try {
    await loadMeta();
    updateOverlayGeometry();
    renderOverview();
    renderDetails();
  } catch (error) {
    console.error(error);
    statusElement.innerHTML = "<i></i> 数据连接失败";
    statusElement.classList.add("busy");
  }
}

start();
