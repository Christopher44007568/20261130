(() => {
  "use strict";

  const $ = (id) => document.getElementById(id);
  const state = {
    manifest: null,
    zMin: 0,
    zMax: 1,
    z: 0,
    targetZ: 0,
    generation: 0,
    controller: null,
    activeURLs: [],
    thumbEls: [],
    activeThumb: -1,
    playing: false,
    playTimer: 0,
    playLast: 0,
    drag: null,
    requestTimer: 0,
  };

  const pad = (n, width) => String(n).padStart(width, "0");
  const clamp = (v, lo, hi) => Math.max(lo, Math.min(hi, v));
  const signed = (v) => `${v >= 0 ? "+" : "−"}${Math.abs(v).toFixed(1)}`;

  function formatError(v) {
    if (!Number.isFinite(v)) return "—";
    if (v < 0.001) return v.toExponential(1);
    return `${(v * 100).toFixed(2)}%`;
  }

  async function init() {
    bindControls();
    try {
      const res = await fetch("/api/manifest", { cache: "no-store" });
      if (!res.ok) throw new Error(`manifest HTTP ${res.status}`);
      const manifest = await res.json();
      state.manifest = manifest;
      setupManifest(manifest);
      const startIndex = Math.floor(manifest.slices.length / 2);
      setPosition(manifest.slices[startIndex].positionMm, true);
    } catch (err) {
      $("timelineStatus").textContent = `无法加载序列：${err.message}`;
      $("sourceChip").innerHTML = "<i></i><span>加载失败</span>";
      showToast(`无法加载序列：${err.message}`);
    }
  }

  function setupManifest(m) {
    state.zMin = m.startZMm;
    state.zMax = m.endZMm;
    $("seriesTitle").textContent = m.title;
    $("sourceChip").innerHTML = `<i></i><span>${m.synthetic ? "合成演示" : "原始 DICOM 层栈"}</span>`;
    $("sliceCounter").textContent = `${pad(1, 2)} / ${pad(m.sliceCount, 2)}`;
    $("stackGeometry").textContent = `${m.width} × ${m.height} · ${m.spacingMm.toFixed(1)} mm`;
    $("zMinLabel").textContent = `${signed(m.startZMm)} mm`;
    $("zMaxLabel").textContent = `${signed(m.endZMm)} mm`;
    $("errorScaleLabel").textContent = `≥ ${(m.errorScale * 100).toFixed(1)}%`;
    $("seriesMeanError").textContent = formatError(m.meanError);
    $("maxError").textContent = formatError(m.maxError);
    const w = m.window;
    $("windowRange").textContent = `${w.tissueLow.toFixed(2)} – ${w.displayHigh.toFixed(2)}`;
    $("timelineStatus").textContent =
      `${m.sliceCount} 层 · 层间距 ${m.spacingMm.toFixed(1)} mm · 编号 / z 已绑定`;

    buildThumbnails(m);
    drawGainChart(m);
  }

  function buildThumbnails(m) {
    const list = $("thumbList");
    const fragment = document.createDocumentFragment();
    const width = String(m.slices[m.slices.length - 1].number).length;
    state.thumbEls = m.slices.map((slice, index) => {
      const button = document.createElement("button");
      button.type = "button";
      button.className = "thumb-card";
      button.dataset.index = String(index);
      button.setAttribute("aria-label", `切片 ${slice.number}，z ${slice.positionMm.toFixed(1)} 毫米`);

      const img = document.createElement("img");
      img.src = slice.thumbnailUrl;
      img.alt = "";
      img.loading = index < 10 ? "eager" : "lazy";
      img.decoding = "async";

      const copy = document.createElement("span");
      copy.className = "thumb-copy";
      const number = document.createElement("strong");
      number.textContent = `#${pad(slice.number, width)}`;
      const z = document.createElement("span");
      z.textContent = `z ${signed(slice.positionMm)} mm`;
      copy.append(number, z);

      const gain = document.createElement("span");
      gain.className = "thumb-gain";
      gain.textContent = `×${slice.exposure.gain.toFixed(2)}`;

      button.append(img, copy, gain);
      button.addEventListener("click", () => setPosition(slice.positionMm, true));
      fragment.append(button);
      return button;
    });
    list.replaceChildren(fragment);
  }

  function drawGainChart(m) {
    const svg = $("gainChart");
    const gains = m.slices.map((s) => s.exposure.gain);
    const lo = Math.min(...gains);
    const hi = Math.max(...gains);
    const span = Math.max(hi - lo, 0.01);
    const points = gains.map((g, i) => {
      const x = gains.length === 1 ? 0 : (i / (gains.length - 1)) * 240;
      const y = 38 - ((g - lo) / span) * 30;
      return [x, y];
    });
    const line = points.map((p) => `${p[0].toFixed(1)},${p[1].toFixed(1)}`).join(" ");
    const area = `0,42 ${line} 240,42`;
    svg.innerHTML = `
      <defs>
        <linearGradient id="gainFill" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0" stop-color="#58e0c1" stop-opacity=".28"/>
          <stop offset="1" stop-color="#58e0c1" stop-opacity="0"/>
        </linearGradient>
      </defs>
      <line x1="0" y1="8" x2="240" y2="8" stroke="rgba(159,185,214,.10)" stroke-width="1"/>
      <line x1="0" y1="23" x2="240" y2="23" stroke="rgba(159,185,214,.10)" stroke-width="1"/>
      <line x1="0" y1="38" x2="240" y2="38" stroke="rgba(159,185,214,.10)" stroke-width="1"/>
      <polygon points="${area}" fill="url(#gainFill)"/>
      <polyline points="${line}" fill="none" stroke="#58e0c1" stroke-width="1.4"
        stroke-linejoin="round" stroke-linecap="round"/>
    `;
    $("gainRange").textContent = `×${lo.toFixed(2)} – ×${hi.toFixed(2)}`;
  }

  function bracket(z) {
    const slices = state.manifest.slices;
    if (z <= slices[0].positionMm) {
      return { low: 0, high: 0, alpha: 0 };
    }
    const last = slices.length - 1;
    if (z >= slices[last].positionMm) {
      return { low: last, high: last, alpha: 0 };
    }
    for (let i = 0; i < last; i++) {
      const a = slices[i].positionMm;
      const b = slices[i + 1].positionMm;
      if (z >= a && z <= b) {
        return { low: i, high: i + 1, alpha: b > a ? (z - a) / (b - a) : 0 };
      }
    }
    return { low: last, high: last, alpha: 0 };
  }

  function nearestIndex(z) {
    const slices = state.manifest.slices;
    let best = 0;
    let dist = Math.abs(z - slices[0].positionMm);
    for (let i = 1; i < slices.length; i++) {
      const d = Math.abs(z - slices[i].positionMm);
      if (d < dist) {
        best = i;
        dist = d;
      }
    }
    return best;
  }

  function setPosition(z, immediate = false) {
    if (!state.manifest) return;
    state.targetZ = clamp(z, state.zMin, state.zMax);
    state.z = state.targetZ;
    updatePositionUI();
    if (immediate) {
      scheduleFrameRequest(0);
    } else {
      scheduleFrameRequest(32);
    }
  }

  function updatePositionUI() {
    const m = state.manifest;
    const slices = m.slices;
    const br = bracket(state.z);
    const low = slices[br.low];
    const high = slices[br.high];
    const isBlend = br.alpha > 0.0005 && br.alpha < 0.9995;
    const width = String(slices[slices.length - 1].number).length;
    const sliceText = isBlend
      ? `#${pad(low.number, width)} ⇄ #${pad(high.number, width)}`
      : `#${pad((br.alpha >= 0.9995 ? high : low).number, width)}`;
    $("sliceLabel").textContent = sliceText;
    $("zLabel").textContent = `z = ${signed(state.z)} mm`;
    $("interpLabel").textContent = isBlend
      ? `2 层 · ${Math.round(br.alpha * 100)}%`
      : "原始层";
    $("interpBadge").textContent = isBlend ? `插值 ${Math.round(br.alpha * 100)}%` : "原始层";
    $("interpBadge").classList.toggle("stable", !isBlend);
    $("positionReadout").textContent = `${signed(state.z)} mm`;

    const nearest = nearestIndex(state.z);
    $("sliceCounter").textContent = `${pad(slices[nearest].number, 2)} / ${pad(m.sliceCount, 2)}`;
    $("timelineStatus").textContent =
      `#${pad(slices[nearest].number, width)} · z ${signed(slices[nearest].positionMm)} mm` +
      (isBlend ? ` · 相邻层 ${Math.round(br.alpha * 100)}%` : " · 原始切片");
    $("positionSlider").value = String(Math.round(
      ((state.z - state.zMin) / Math.max(state.zMax - state.zMin, 1e-6)) * 1000
    ));
    updateThumbnailSelection(br, nearest);
    const currentError = isBlend
      ? low.exposure ? interpolate(low.meanError, high.meanError, br.alpha) : m.meanError
      : (br.alpha >= 0.9995 ? high : low).meanError;
    if (Number.isFinite(currentError)) {
      $("meanError").textContent = formatError(currentError);
    }
  }

  function interpolate(a, b, t) {
    return (a ?? 0) * (1 - t) + (b ?? 0) * t;
  }

  function updateThumbnailSelection(br, nearest) {
    state.thumbEls.forEach((el, i) => {
      el.classList.toggle("is-active", i === nearest);
      el.classList.toggle("is-near", i === br.low || i === br.high);
    });
    if (state.activeThumb !== nearest) {
      state.activeThumb = nearest;
      const el = state.thumbEls[nearest];
      if (el) el.scrollIntoView({ block: "nearest", behavior: "smooth" });
    }
  }

  function scheduleFrameRequest(delay) {
    clearTimeout(state.requestTimer);
    state.requestTimer = setTimeout(() => requestFrames(state.z), delay);
  }

  async function requestFrames(z) {
    if (!state.manifest) return;
    const generation = ++state.generation;
    if (state.controller) state.controller.abort();
    const controller = new AbortController();
    state.controller = controller;
    setLoading(true);
    try {
      const results = await Promise.allSettled([
        fetchFrame("corrected", z, controller.signal),
        fetchFrame("error", z, controller.signal),
      ]);
      const failed = results.find((result) => result.status === "rejected");
      if (failed) {
        results.forEach((result) => {
          if (result.status === "fulfilled") URL.revokeObjectURL(result.value.url);
        });
        if (failed.reason.name !== "AbortError") {
          showToast(`帧渲染失败：${failed.reason.message}`);
        }
        return;
      }
      const [corrected, errorMap] = results.map((result) => result.value);
      if (generation !== state.generation) {
        URL.revokeObjectURL(corrected.url);
        URL.revokeObjectURL(errorMap.url);
        return;
      }
      const oldURLs = state.activeURLs;
      state.activeURLs = [corrected.url, errorMap.url];
      $("correctedImage").src = corrected.url;
      $("errorImage").src = errorMap.url;
      const meanError = Number(corrected.headers.get("X-Mean-Error"));
      if (Number.isFinite(meanError)) {
        $("meanError").textContent = formatError(meanError);
      }
      const interpolated = corrected.headers.get("X-Interpolated") === "1";
      $("interpBadge").classList.toggle("stable", !interpolated);
      window.setTimeout(() => {
        oldURLs.forEach((url) => URL.revokeObjectURL(url));
      }, 900);
    } catch (err) {
      showToast(`帧渲染失败：${err.message}`);
    } finally {
      if (generation === state.generation) setLoading(false);
    }
  }

  async function fetchFrame(kind, z, signal) {
    const url = `/api/frame?kind=${kind}&z=${z.toFixed(4)}`;
    const res = await fetch(url, { signal, cache: "force-cache" });
    if (!res.ok) throw new Error(`${kind} HTTP ${res.status}`);
    const blob = await res.blob();
    const objectURL = URL.createObjectURL(blob);
    const probe = new Image();
    probe.src = objectURL;
    try {
      await probe.decode();
    } catch {
      // Older browsers can still display the image after a successful fetch.
    }
    return { url: objectURL, headers: res.headers };
  }

  function setLoading(loading) {
    $("loadShimmer").classList.toggle("is-loading", loading);
  }

  function stepSlice(direction) {
    if (!state.manifest) return;
    const slices = state.manifest.slices;
    const br = bracket(state.z);
    let index = nearestIndex(state.z);
    const atSlice = Math.abs(state.z - slices[index].positionMm) < 1e-5;
    if (!atSlice) {
      index = direction > 0 ? br.high : br.low;
    } else {
      index = clamp(index + direction, 0, slices.length - 1);
    }
    setPosition(slices[index].positionMm, true);
  }

  function togglePlay() {
    state.playing = !state.playing;
    $("playButton").classList.toggle("is-playing", state.playing);
    $("playText").textContent = state.playing ? "暂停" : "播放";
    $("playButton").setAttribute("aria-label", state.playing ? "暂停卷帘" : "播放卷帘");
    if (state.playing) {
      state.playLast = 0;
      state.playTimer = requestAnimationFrame(playTick);
    } else {
      cancelAnimationFrame(state.playTimer);
    }
  }

  function playTick(timestamp) {
    if (!state.playing) return;
    if (!state.playLast) state.playLast = timestamp;
    if (timestamp - state.playLast >= 78) {
      state.playLast = timestamp;
      let next = state.z + state.manifest.spacingMm * 0.19;
      if (next > state.zMax + 0.001) next = state.zMin;
      setPosition(next, false);
    }
    state.playTimer = requestAnimationFrame(playTick);
  }

  function bindControls() {
    $("prevButton").addEventListener("click", (e) => {
      e.stopPropagation();
      stepSlice(-1);
    });
    $("nextButton").addEventListener("click", (e) => {
      e.stopPropagation();
      stepSlice(1);
    });
    $("playButton").addEventListener("click", togglePlay);
    $("positionSlider").addEventListener("input", (e) => {
      const t = Number(e.target.value) / 1000;
      setPosition(state.zMin + t * (state.zMax - state.zMin), false);
    });
    $("aboutButton").addEventListener("click", () => {
      const dialog = $("aboutDialog");
      if (typeof dialog.showModal === "function") dialog.showModal();
    });

    const viewer = $("viewer");
    viewer.addEventListener("wheel", (e) => {
      e.preventDefault();
      const direction = e.deltaY > 0 ? 1 : -1;
      const scale = e.deltaMode === 1 ? 18 : 1;
      setPosition(state.z + direction * state.manifest.spacingMm * 0.16 * scale, false);
    }, { passive: false });

    viewer.addEventListener("pointerdown", (e) => {
      if (e.button !== 0 || e.target.closest("button")) return;
      state.drag = { y: e.clientY, z: state.z };
      viewer.setPointerCapture(e.pointerId);
      viewer.focus({ preventScroll: true });
    });
    viewer.addEventListener("pointermove", (e) => {
      if (!state.drag) return;
      const delta = (state.drag.y - e.clientY) * state.manifest.spacingMm * 0.085;
      setPosition(state.drag.z + delta, false);
    });
    const endDrag = (e) => {
      if (!state.drag) return;
      state.drag = null;
      if (viewer.hasPointerCapture(e.pointerId)) viewer.releasePointerCapture(e.pointerId);
    };
    viewer.addEventListener("pointerup", endDrag);
    viewer.addEventListener("pointercancel", endDrag);

    window.addEventListener("keydown", (e) => {
      if (!state.manifest) return;
      const tag = document.activeElement && document.activeElement.tagName;
      if (tag === "INPUT" || tag === "TEXTAREA" || $("aboutDialog").open) return;
      if (e.code === "ArrowLeft" || e.code === "ArrowUp") {
        e.preventDefault();
        stepSlice(-1);
      } else if (e.code === "ArrowRight" || e.code === "ArrowDown") {
        e.preventDefault();
        stepSlice(1);
      } else if (e.code === "Home") {
        e.preventDefault();
        setPosition(state.zMin, true);
      } else if (e.code === "End") {
        e.preventDefault();
        setPosition(state.zMax, true);
      } else if (e.code === "Space") {
        e.preventDefault();
        togglePlay();
      }
    });
  }

  let toastTimer = 0;
  function showToast(message) {
    const toast = $("toast");
    toast.textContent = message;
    toast.classList.add("is-visible");
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => toast.classList.remove("is-visible"), 3200);
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", init);
  } else {
    init();
  }
})();
