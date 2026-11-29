"use strict";

const SENSOR_DEFAULTS = [
  { name: "S1", x: 2.55, y: 4.95, height: 2.85, yaw: 3, pitch: 58, range: 8.8, hfov: 92, vfov: 64, color: "#68e8d2" },
  { name: "S2", x: 1.65, y: 7.75, height: 2.65, yaw: 332, pitch: 56, range: 8.2, hfov: 88, vfov: 62, color: "#ffd166" },
  { name: "S3", x: 12.35, y: 7.75, height: 2.70, yaw: 208, pitch: 57, range: 8.4, hfov: 90, vfov: 63, color: "#80aaff" },
  { name: "S4", x: 1.70, y: 1.65, height: 2.75, yaw: 27, pitch: 59, range: 8.3, hfov: 91, vfov: 64, color: "#ff8fa3" },
  { name: "S5", x: 12.15, y: 1.60, height: 2.60, yaw: 151, pitch: 55, range: 8.5, hfov: 89, vfov: 62, color: "#c3ef81" }
];

const VIEW_INFO = {
  single: {
    eyebrow: "VIEW 01 / FRUSTUM",
    title: "单传感器视锥",
    description: "从真实三维视锥出发，墙体在射线命中前截断覆盖。",
    alt: "单传感器视锥覆盖图"
  },
  multi: {
    eyebrow: "VIEW 02 / AGGREGATE",
    title: "多点布置热图",
    description: "每格取最强传感器质量，白色轮廓标出双传感器重叠区。",
    alt: "多传感器覆盖热图"
  },
  blind: {
    eyebrow: "VIEW 03 / GAP ANALYSIS",
    title: "盲区与失效范围",
    description: "低于需求阈值的区域以红色斜纹标出，墙角与背向区域无处遁形。",
    alt: "传感器盲区图"
  }
};

const state = {
  mode: "single",
  sensor: 0,
  threshold: 0.30,
  sensors: SENSOR_DEFAULTS.map(sensor => ({ ...sensor }))
};

const el = {
  image: document.getElementById("reportImage"),
  loading: document.getElementById("reportLoading"),
  solving: document.getElementById("solving"),
  tabs: [...document.querySelectorAll(".mode-tab")],
  stageEyebrow: document.getElementById("stageEyebrow"),
  stageTitle: document.getElementById("stageTitle"),
  stageDescription: document.getElementById("stageDescription"),
  renderMeta: document.getElementById("renderMeta"),
  sensorPicker: document.getElementById("sensorPicker"),
  sensorPosition: document.getElementById("sensorPosition"),
  yaw: document.getElementById("yawRange"),
  yawValue: document.getElementById("yawValue"),
  pitch: document.getElementById("pitchRange"),
  pitchValue: document.getElementById("pitchValue"),
  range: document.getElementById("rangeRange"),
  rangeValue: document.getElementById("rangeValue"),
  threshold: document.getElementById("thresholdRange"),
  thresholdValue: document.getElementById("thresholdValue"),
  coveredPct: document.getElementById("coveredPct"),
  blindPct: document.getElementById("blindPct"),
  coveredBar: document.getElementById("coveredBar"),
  blindBar: document.getElementById("blindBar"),
  meanQuality: document.getElementById("meanQuality"),
  overlapPct: document.getElementById("overlapPct"),
  wallLoss: document.getElementById("wallLoss"),
  metricBadge: document.getElementById("metricBadge"),
  reset: document.getElementById("resetButton"),
  download: document.getElementById("downloadFull")
};

let renderTimer = 0;
let requestSequence = 0;
let statsAbort = null;

function activeSensor() {
  return state.sensors[state.sensor];
}

function clamp(value, min, max) {
  return Math.max(min, Math.min(max, value));
}

function roundTo(value, digits) {
  const power = 10 ** digits;
  return Math.round(value * power) / power;
}

function compactNumber(value, digits = 1) {
  return Number(value).toFixed(digits);
}

function formatYaw(value) {
  return `${String(Math.round(value)).padStart(3, "0")}°`;
}

function applyURLState() {
  const query = new URLSearchParams(window.location.search);
  if (VIEW_INFO[query.get("view")]) {
    state.mode = query.get("view");
  }
  const sensor = Number.parseInt(query.get("sensor"), 10);
  if (Number.isFinite(sensor)) {
    state.sensor = clamp(sensor, 0, state.sensors.length - 1);
  }
  const threshold = Number.parseFloat(query.get("threshold"));
  if (Number.isFinite(threshold)) {
    state.threshold = clamp(threshold, 0.05, 0.90);
  }
  const sensorState = state.sensors[state.sensor];
  const overrides = ["yaw", "pitch", "range", "hfov", "vfov"];
  for (const key of overrides) {
    const value = Number.parseFloat(query.get(key));
    if (Number.isFinite(value)) {
      sensorState[key] = value;
    }
  }
  sensorState.yaw = ((sensorState.yaw % 360) + 360) % 360;
  sensorState.pitch = clamp(sensorState.pitch, 18, 86);
  sensorState.range = clamp(sensorState.range, 2.5, 12);
}

function buildParams() {
  const sensor = activeSensor();
  const params = new URLSearchParams({
    view: state.mode,
    sensor: String(state.sensor),
    threshold: compactNumber(state.threshold, 2),
    yaw: compactNumber(sensor.yaw, 2),
    pitch: compactNumber(sensor.pitch, 2),
    range: compactNumber(sensor.range, 2),
    hfov: compactNumber(sensor.hfov, 2),
    vfov: compactNumber(sensor.vfov, 2)
  });
  return params;
}

function syncControls() {
  const sensor = activeSensor();
  el.yaw.value = String(Math.round(sensor.yaw));
  el.pitch.value = String(Math.round(sensor.pitch));
  el.range.value = String(sensor.range);
  el.threshold.value = String(state.threshold);
  el.yawValue.textContent = formatYaw(sensor.yaw);
  el.pitchValue.textContent = `${String(Math.round(sensor.pitch)).padStart(3, "0")}°`;
  el.rangeValue.textContent = `${compactNumber(sensor.range)} m`;
  el.thresholdValue.textContent = compactNumber(state.threshold, 2);
  el.metricBadge.textContent = `Q ≥ ${compactNumber(state.threshold, 2)}`;
  el.sensorPosition.textContent =
    `X ${compactNumber(sensor.x, 2)} / Y ${compactNumber(sensor.y, 2)} · H ${compactNumber(sensor.height, 2)} m`;
  for (const button of el.sensorPicker.querySelectorAll(".sensor-chip")) {
    button.classList.toggle("is-active", Number(button.dataset.sensor) === state.sensor);
  }
}

function syncModeUI() {
  const info = VIEW_INFO[state.mode];
  el.stageEyebrow.textContent = info.eyebrow;
  el.stageTitle.textContent = info.title;
  el.stageDescription.textContent = info.description;
  el.image.alt = info.alt;
  for (const tab of el.tabs) {
    tab.classList.toggle("is-active", tab.dataset.mode === state.mode);
  }
}

function populateSensors() {
  el.sensorPicker.replaceChildren();
  state.sensors.forEach((sensor, index) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "sensor-chip";
    button.dataset.sensor = String(index);
    button.textContent = sensor.name;
    button.title = `${sensor.name} · ${sensor.x.toFixed(2)}, ${sensor.y.toFixed(2)} m`;
    button.style.setProperty("--sensor-color", sensor.color);
    button.addEventListener("click", () => {
      state.sensor = index;
      syncControls();
      scheduleRender(false);
    });
    el.sensorPicker.append(button);
  });
}

function setBusy(busy) {
  el.loading.classList.toggle("is-visible", busy);
  el.solving.classList.toggle("is-visible", busy);
}

function scheduleRender(immediate = true) {
  window.clearTimeout(renderTimer);
  const wait = immediate ? 0 : 110;
  renderTimer = window.setTimeout(requestRender, wait);
}

function requestRender() {
  const sequence = ++requestSequence;
  const params = buildParams();
  const query = params.toString();
  setBusy(true);

  const imageURL = `/api/render?${query}&seq=${sequence}`;
  el.image.onload = () => {
    if (sequence !== requestSequence) return;
    el.image.classList.add("is-loaded");
    setBusy(false);
  };
  el.image.onerror = () => {
    if (sequence !== requestSequence) return;
    setBusy(false);
    el.renderMeta.textContent = "渲染失败，请检查 Go 服务日志";
  };
  el.image.src = imageURL;
  el.download.href = `/api/render?${query}&full=1`;
  el.download.download = `sightfield-${state.mode}.png`;
  fetchStats(query, sequence);
  window.history.replaceState(null, "", `?${query}`);
}

async function fetchStats(query, sequence) {
  if (statsAbort) {
    statsAbort.abort();
  }
  statsAbort = new AbortController();
  try {
    const response = await fetch(`/api/stats?${query}`, {
      signal: statsAbort.signal,
      cache: "no-store"
    });
    if (!response.ok) {
      throw new Error(`stats status ${response.status}`);
    }
    const data = await response.json();
    if (sequence === requestSequence) {
      updateStats(data);
    }
  } catch (error) {
    if (error.name !== "AbortError" && sequence === requestSequence) {
      el.renderMeta.textContent = "统计读取失败";
    }
  }
}

function updateStats(data) {
  const covered = clamp(data.coveredPct || 0, 0, 100);
  const blind = clamp(data.blindPct || 0, 0, 100);
  const target = data.targetArea || 0;
  const overlap = target > 0 ? (data.redundantArea / target) * 100 : 0;
  const wallLoss = target > 0 ? (data.blockedArea / target) * 100 : 0;

  el.coveredPct.textContent = `${compactNumber(covered)}%`;
  el.blindPct.textContent = `${compactNumber(blind)}%`;
  el.coveredBar.style.width = `${covered}%`;
  el.blindBar.style.width = `${blind}%`;
  el.meanQuality.textContent = compactNumber(data.meanQuality || 0, 2);
  el.overlapPct.textContent = `${compactNumber(overlap)}%`;
  el.wallLoss.textContent = `${compactNumber(wallLoss)}%`;
  el.metricBadge.textContent = `Q ≥ ${compactNumber(data.threshold || state.threshold, 2)}`;

  const sensorCount = Array.isArray(data.sensors) ? data.sensors.length : 0;
  el.renderMeta.textContent =
    `目标 ${compactNumber(target)} m² · ${sensorCount} 台传感器 · ${compactNumber(data.blockedArea || 0)} m² 墙体损失`;

  if (state.mode === "single" && data.sensors && data.sensors[0]) {
    el.stageEyebrow.textContent = `${VIEW_INFO.single.eyebrow} / ${data.sensors[0].name}`;
  } else {
    el.stageEyebrow.textContent = VIEW_INFO[state.mode].eyebrow;
  }
}

function bindControls() {
  for (const tab of el.tabs) {
    tab.addEventListener("click", () => {
      state.mode = tab.dataset.mode;
      syncModeUI();
      scheduleRender(true);
    });
  }

  el.yaw.addEventListener("input", event => {
    const sensor = activeSensor();
    sensor.yaw = Number(event.target.value) % 360;
    el.yawValue.textContent = formatYaw(sensor.yaw);
    scheduleRender(false);
  });

  el.pitch.addEventListener("input", event => {
    const sensor = activeSensor();
    sensor.pitch = Number(event.target.value);
    el.pitchValue.textContent = `${String(Math.round(sensor.pitch)).padStart(3, "0")}°`;
    scheduleRender(false);
  });

  el.range.addEventListener("input", event => {
    const sensor = activeSensor();
    sensor.range = roundTo(Number(event.target.value), 1);
    el.rangeValue.textContent = `${compactNumber(sensor.range)} m`;
    scheduleRender(false);
  });

  el.threshold.addEventListener("input", event => {
    state.threshold = roundTo(Number(event.target.value), 2);
    el.thresholdValue.textContent = compactNumber(state.threshold, 2);
    el.metricBadge.textContent = `Q ≥ ${compactNumber(state.threshold, 2)}`;
    scheduleRender(false);
  });

  el.reset.addEventListener("click", () => {
    state.sensors = SENSOR_DEFAULTS.map(sensor => ({ ...sensor }));
    state.sensor = 0;
    state.threshold = 0.30;
    syncControls();
    scheduleRender(true);
  });
}

function init() {
  applyURLState();
  populateSensors();
  syncModeUI();
  syncControls();
  bindControls();
  if (el.image.complete && el.image.naturalWidth > 0) {
    el.image.classList.add("is-loaded");
  }
  requestRender();
}

init();
