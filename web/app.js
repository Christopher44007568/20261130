(() => {
  "use strict";

  const FOCUS_MIN = 0.3;
  const FOCUS_CONTROL_MAX = 30;
  const COC_MM = 0.029;

  const fallbackConfig = {
    lenses: [
      { id: "prime32", name: "PRIME 32", focalMm: 32, aperture: 1.8 },
      { id: "prime50", name: "PRIME 50", focalMm: 50, aperture: 2.0 },
      { id: "prime85", name: "PRIME 85", focalMm: 85, aperture: 2.8 }
    ],
    presets: [
      { label: "16:9", w: 16, h: 9 },
      { label: "2.39:1", w: 2.39, h: 1 },
      { label: "4:3", w: 4, h: 3 },
      { label: "1:1", w: 1, h: 1 },
      { label: "9:16", w: 9, h: 16 }
    ],
    defaults: {
      lensId: "prime50", focusM: 3, aspect: "16:9",
      width: 1280, height: 720, minFocusM: 0.3, maxFocusM: 100
    }
  };

  const state = {
    config: fallbackConfig,
    aspect: 16 / 9,
    aspectLabel: "16:9",
    lensId: "prime50",
    focusM: 3,
    safe: true,
    thirds: true,
    center: true,
    mask: true,
    sourceName: "BUILT-IN PLATE",
    monitorSeq: 0,
    originalSeq: 0,
    renderTimer: 0,
    loader: null,
    toastTimer: 0
  };

  const $ = (selector) => document.querySelector(selector);
  const originalImage = $("#originalImage");
  const monitorImage = $("#monitorImage");
  const aspectOptions = $("#aspectOptions");
  const lensOptions = $("#lensOptions");
  const focusRange = $("#focusRange");
  const customAspect = $("#customAspect");
  const exportMonitor = $("#exportMonitor");
  const exportOriginal = $("#exportOriginal");
  const renderState = $("#renderState");

  async function init() {
    bindStaticControls();
    try {
      const response = await fetch("/api/config", { cache: "no-store" });
      if (!response.ok) throw new Error("配置加载失败");
      state.config = await response.json();
    } catch (error) {
      toast(error.message + "，使用内置配置", true);
    }
    state.lensId = state.config.defaults.lensId || "prime50";
    state.focusM = Number(state.config.defaults.focusM || 3);
    state.aspect = ratioFromLabel(state.config.defaults.aspect || "16:9");
    state.aspectLabel = labelForRatio(state.aspect);
    state.sourceName = state.config.source || "BUILT-IN PLATE";
    $("#sourceLabel").textContent = state.sourceName;

    buildAspectButtons();
    buildLensButtons();
    syncFocusControl();
    syncControls();
    refreshOriginal();
    refreshMonitor(0);
  }

  function bindStaticControls() {
    $("#applyAspect").addEventListener("click", applyCustomAspect);
    customAspect.addEventListener("keydown", (event) => {
      if (event.key === "Enter") applyCustomAspect();
    });

    focusRange.addEventListener("input", () => {
      state.focusM = sliderToFocus(Number(focusRange.value));
      syncReadouts();
      scheduleMonitor(55);
    });
    focusRange.addEventListener("change", () => scheduleMonitor(0));

    $("#safeToggle").addEventListener("change", (event) => {
      state.safe = event.target.checked;
      syncReadouts();
      scheduleMonitor(0);
    });
    $("#thirdsToggle").addEventListener("change", (event) => {
      state.thirds = event.target.checked;
      scheduleMonitor(0);
    });
    $("#centerToggle").addEventListener("change", (event) => {
      state.center = event.target.checked;
      scheduleMonitor(0);
    });
    $("#maskToggle").addEventListener("change", (event) => {
      state.mask = event.target.checked;
      scheduleMonitor(0);
    });

    $("#focusPresets").addEventListener("click", (event) => {
      const button = event.target.closest("button[data-distance]");
      if (!button) return;
      state.focusM = button.dataset.distance === "inf"
        ? Infinity
        : Number(button.dataset.distance);
      syncFocusControl();
      scheduleMonitor(0);
    });

    $("#plateInput").addEventListener("change", uploadPlate);
    $("#resetPlate").addEventListener("click", resetPlate);
  }

  function buildAspectButtons() {
    aspectOptions.replaceChildren();
    for (const preset of state.config.presets) {
      const button = document.createElement("button");
      button.type = "button";
      button.dataset.ratio = String(preset.w / preset.h);
      button.textContent = preset.label;
      button.addEventListener("click", () => {
        state.aspect = preset.w / preset.h;
        state.aspectLabel = preset.label;
        customAspect.value = preset.label;
        syncAspectButtons();
        syncReadouts();
        scheduleMonitor(0);
      });
      aspectOptions.append(button);
    }
    syncAspectButtons();
  }

  function buildLensButtons() {
    lensOptions.replaceChildren();
    for (const lens of state.config.lenses) {
      const button = document.createElement("button");
      button.type = "button";
      button.dataset.lens = lens.id;
      const name = document.createElement("b");
      name.textContent = lens.name;
      const spec = document.createElement("span");
      spec.textContent = `${formatNumber(lens.focalMm)} mm · T${formatNumber(lens.aperture)}`;
      button.append(name, spec);
      button.addEventListener("click", () => selectLens(lens.id));
      lensOptions.append(button);
    }
  }

  function selectLens(lensID) {
    const lens = lensByID(lensID);
    if (!lens) return;
    // Focal length is read from the new profile every time. No previous
    // focal value is retained in state or sent to the renderer.
    state.lensId = lensID;
    syncControls();
    scheduleMonitor(0);
  }

  function applyCustomAspect() {
    const parsed = parseRatio(customAspect.value);
    if (!parsed) {
      toast("比例格式无效，请输入如 2.00:1 或 1.85", true);
      return;
    }
    state.aspect = parsed;
    state.aspectLabel = labelForRatio(parsed);
    customAspect.value = state.aspectLabel;
    syncAspectButtons();
    syncReadouts();
    scheduleMonitor(0);
  }

  function syncControls() {
    const lens = lensByID(state.lensId) || state.config.lenses[0];
    for (const button of lensOptions.querySelectorAll("button")) {
      const selected = button.dataset.lens === lens.id;
      button.classList.toggle("selected", selected);
      button.setAttribute("aria-pressed", String(selected));
    }
    $("#focalReadout").innerHTML = `${formatNumber(lens.focalMm)}<em>MM</em>`;
    $("#lensMeta").textContent = `${lens.name} · T${formatNumber(lens.aperture)}`;
    syncAspectButtons();
    syncReadouts();
  }

  function syncAspectButtons() {
    for (const button of aspectOptions.querySelectorAll("button")) {
      const selected = Math.abs(Number(button.dataset.ratio) - state.aspect) < 0.0005;
      button.classList.toggle("selected", selected);
      button.setAttribute("aria-pressed", String(selected));
    }
  }

  function syncFocusControl() {
    focusRange.value = String(Math.round(focusToSlider(state.focusM)));
    syncReadouts();
  }

  function syncReadouts() {
    const lens = lensByID(state.lensId) || state.config.lenses[0];
    const focal = `${formatNumber(lens.focalMm)} mm`;
    $("#focalStat").textContent = focal;
    $("#frameStat").textContent = state.aspectLabel;
    $("#focusStat").textContent = formatFocus(state.focusM);
    $("#focusReadout").innerHTML = `${formatFocusValue(state.focusM)} <em>${isFinite(state.focusM) ? "m" : ""}</em>`;
    $("#safeStat").textContent = state.safe ? "90 / 80" : "OFF";
    $("#dofReadout").textContent = dofLabel(lens, state.focusM);
    for (const button of $("#focusPresets").querySelectorAll("button")) {
      const value = button.dataset.distance === "inf" ? Infinity : Number(button.dataset.distance);
      const selected = (isFinite(value) && isFinite(state.focusM) && Math.abs(value - state.focusM) < 0.001)
        || (!isFinite(value) && !isFinite(state.focusM));
      button.classList.toggle("selected", selected);
    }
    updateExportLinks();
  }

  function updateExportLinks() {
    exportMonitor.href = `/api/export?${queryString("monitor")}`;
    exportOriginal.href = `/api/export?${queryString("original")}`;
  }

  function queryString(mode) {
    const params = new URLSearchParams({
      mode,
      lens: state.lensId,
      focus: isFinite(state.focusM) ? state.focusM.toFixed(3) : "inf",
      aspect: state.aspect.toFixed(5),
      safe: state.safe ? "1" : "0",
      thirds: state.thirds ? "1" : "0",
      center: state.center ? "1" : "0",
      mask: state.mask ? "1" : "0"
    });
    return params.toString();
  }

  function scheduleMonitor(delay) {
    window.clearTimeout(state.renderTimer);
    if (delay === 0) {
      refreshMonitor(0);
      return;
    }
    state.renderTimer = window.setTimeout(() => refreshMonitor(0), delay);
  }

  function refreshMonitor() {
    const sequence = ++state.monitorSeq;
    const url = `/api/frame?${queryString("monitor")}`;
    setRendering(true);
    loadImage(url, sequence, "monitor");
  }

  function refreshOriginal() {
    const sequence = ++state.originalSeq;
    const params = new URLSearchParams({ mode: "original" });
    loadImage(`/api/frame?${params}`, sequence, "original");
  }

  function loadImage(url, sequence, kind) {
    if (kind === "monitor" && state.loader) {
      state.loader.onload = null;
      state.loader.onerror = null;
    }
    const loader = new Image();
    if (kind === "monitor") state.loader = loader;
    loader.onload = () => {
      if (kind === "monitor" && sequence !== state.monitorSeq) return;
      if (kind === "original" && sequence !== state.originalSeq) return;
      (kind === "monitor" ? monitorImage : originalImage).src = url;
      if (kind === "monitor") setRendering(false);
    };
    loader.onerror = () => {
      if (kind === "monitor" && sequence === state.monitorSeq) {
        setRendering(false, true);
        toast("画面渲染失败，请检查参数", true);
      }
    };
    loader.src = url;
  }

  function setRendering(active, failed) {
    renderState.textContent = failed ? "ERROR" : active ? "RENDERING" : "READY";
    renderState.style.color = failed ? "var(--red)" : active ? "var(--orange)" : "var(--lime)";
  }

  async function uploadPlate() {
    const file = $("#plateInput").files[0];
    if (!file) return;
    if (file.size > 24 * 1024 * 1024) {
      toast("图片不能超过 24 MB", true);
      $("#plateInput").value = "";
      return;
    }
    $("#sourceLabel").textContent = "UPLOADING…";
    const body = new FormData();
    body.append("file", file);
    try {
      const response = await fetch("/api/source", { method: "POST", body });
      if (!response.ok) throw new Error((await response.text()).trim() || "上传失败");
      const result = await response.json();
      state.sourceName = result.source || file.name;
      $("#sourceLabel").textContent = state.sourceName;
      refreshOriginal();
      scheduleMonitor(0);
      toast("画面已载入");
    } catch (error) {
      $("#sourceLabel").textContent = state.sourceName;
      toast(error.message, true);
    } finally {
      $("#plateInput").value = "";
    }
  }

  async function resetPlate() {
    try {
      const response = await fetch("/api/source", { method: "DELETE" });
      if (!response.ok) throw new Error("恢复失败");
      state.sourceName = "BUILT-IN PLATE";
      $("#sourceLabel").textContent = state.sourceName;
      refreshOriginal();
      scheduleMonitor(0);
      toast("已恢复内置测试画面");
    } catch (error) {
      toast(error.message, true);
    }
  }

  function lensByID(id) {
    return state.config.lenses.find((lens) => lens.id === id);
  }

  function parseRatio(raw) {
    let value = String(raw).trim().toLowerCase().replace(/\s+/g, "");
    value = value.replace(/x/g, ":").replace(/\//g, ":");
    if (!value) return null;
    let width;
    let height;
    if (value.includes(":")) {
      const parts = value.split(":");
      if (parts.length !== 2) return null;
      width = Number(parts[0]);
      height = Number(parts[1]);
    } else {
      width = Number(value);
      height = 1;
    }
    if (!Number.isFinite(width) || !Number.isFinite(height) || width <= 0 || height <= 0) return null;
    const ratio = width / height;
    if (ratio < 0.2 || ratio > 5) return null;
    return ratio;
  }

  function ratioFromLabel(label) {
    return parseRatio(label) || 16 / 9;
  }

  function labelForRatio(ratio) {
    const preset = state.config.presets.find((item) => Math.abs(item.w / item.h - ratio) < 0.0005);
    if (preset) return preset.label;
    const number = ratio.toFixed(2).replace(/0+$/, "").replace(/\.$/, "");
    return `${number}:1`;
  }

  function formatNumber(value) {
    const number = Number(value);
    if (!Number.isFinite(number)) return "0";
    return Number.isInteger(number) ? String(number) : number.toFixed(1);
  }

  function formatFocus(distance) {
    if (!Number.isFinite(distance)) return "∞";
    return `${distance < 10 ? distance.toFixed(2) : distance.toFixed(1)} m`;
  }

  function formatFocusValue(distance) {
    if (!Number.isFinite(distance)) return "∞";
    return distance < 10 ? distance.toFixed(2) : distance.toFixed(1);
  }

  function sliderToFocus(value) {
    const t = Math.max(0, Math.min(1000, value)) / 1000;
    if (t >= 0.995) return Infinity;
    return FOCUS_MIN * Math.pow(FOCUS_CONTROL_MAX / FOCUS_MIN, t / 0.995);
  }

  function focusToSlider(distance) {
    if (!Number.isFinite(distance)) return 1000;
    const clamped = Math.max(FOCUS_MIN, Math.min(FOCUS_CONTROL_MAX, distance));
    return Math.log(clamped / FOCUS_MIN) / Math.log(FOCUS_CONTROL_MAX / FOCUS_MIN) * 995;
  }

  function depthOfField(lens, focus) {
    const focal = lens.focalMm / 1000;
    const aperture = Math.max(1, lens.aperture);
    const coc = COC_MM / 1000;
    const hyperfocal = focal * focal / (aperture * coc) + focal;
    if (!Number.isFinite(focus) || focus >= hyperfocal) {
      return { near: hyperfocal, far: Infinity };
    }
    return {
      near: focus * (hyperfocal - focal) / (hyperfocal + focus - 2 * focal),
      far: focus * (hyperfocal - focal) / (hyperfocal - focus)
    };
  }

  function dofLabel(lens, focus) {
    if (!lens || !Number.isFinite(focus)) {
      const result = depthOfField(lens || state.config.lenses[0], focus);
      return `DOF ${result.near.toFixed(2)} m → ∞`;
    }
    const dof = depthOfField(lens, focus);
    return `DOF ${dof.near.toFixed(2)}–${Number.isFinite(dof.far) ? dof.far.toFixed(2) : "∞"} m`;
  }

  function toast(message, error = false) {
    const element = $("#toast");
    element.textContent = message;
    element.classList.toggle("error", error);
    element.classList.add("show");
    window.clearTimeout(state.toastTimer);
    state.toastTimer = window.setTimeout(() => element.classList.remove("show"), 3200);
  }

  init().catch((error) => {
    console.error(error);
    toast("监视器初始化失败", true);
  });
})();
