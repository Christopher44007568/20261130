(() => {
  "use strict";

  const duration = Math.max(0.01, Number(window.__SIM_DURATION__) || 1);
  const scene = document.getElementById("scene");
  const playButton = document.getElementById("playButton");
  const playIcon = document.getElementById("playIcon");
  const playLabel = document.getElementById("playLabel");
  const statusPill = document.getElementById("statusPill");
  const statusText = document.getElementById("statusText");
  const clock = document.getElementById("clock");
  const clockInline = document.getElementById("clockInline");
  const durationLabel = document.getElementById("durationLabel");
  const scrubber = document.getElementById("scrubber");
  const modeLabel = document.getElementById("modeLabel");
  const speedTop = document.getElementById("speedReadoutTop");

  let time = 0;
  let playing = true;
  let lastFrame = performance.now();
  let lastRefresh = 0;
  let inFlight = false;
  let queued = false;

  scrubber.max = String(duration);
  durationLabel.textContent = formatTime(duration, false);
  hydrateFromScene();
  updateClock();
  updateControls();

  function formatTime(seconds, wrap = true) {
    const safe = wrap ? ((seconds % duration) + duration) % duration : Math.max(0, seconds);
    const mins = Math.floor(safe / 60);
    const secs = safe - mins * 60;
    return String(mins).padStart(2, "0") + ":" + secs.toFixed(2).padStart(5, "0");
  }

  function updateClock() {
    const text = formatTime(time);
    clock.textContent = text;
    clockInline.textContent = text;
    scrubber.value = String(time);
  }

  function updateControls() {
    playButton.classList.toggle("is-paused", !playing);
    playButton.setAttribute("aria-label", playing ? "Pause playback" : "Resume playback");
    playIcon.textContent = playing ? "Ⅱ" : "▶";
    playLabel.textContent = playing ? "PAUSE" : "PLAY";
    statusPill.classList.toggle("is-live", playing);
    statusPill.classList.toggle("is-paused", !playing);
    statusText.textContent = playing ? "LIVE" : "PAUSED";
    modeLabel.textContent = playing
      ? "4-FRAME CONTINUOUS CAPTURE"
      : "HOLD · CURSOR FROZEN WITH SCENE";
  }

  function hydrateFromScene() {
    const fragment = scene.querySelector(".scene-fragment");
    if (!fragment) return;
    const t = Number(fragment.dataset.time);
    if (Number.isFinite(t)) time = Math.max(0, Math.min(duration, t));
    const speed = Number(fragment.dataset.speed || 0) * 3.6;
    speedTop.textContent = speed.toFixed(1);
  }

  function applyScene(html) {
    const wasPaused = !playing;
    scene.innerHTML = html;
    const fragment = scene.querySelector(".scene-fragment");
    if (!fragment) return;

    const serverTime = Number(fragment.dataset.time);
    const speed = Number(fragment.dataset.speed || 0) * 3.6;
    speedTop.textContent = speed.toFixed(1);
    if (wasPaused && Number.isFinite(serverTime)) {
      time = serverTime;
      updateClock();
    }
  }

  async function refresh() {
    if (inFlight) {
      queued = true;
      return;
    }
    inFlight = true;
    const requestedAt = time;
    try {
      const response = await fetch("/api/scene?t=" + requestedAt.toFixed(4), { cache: "no-store" });
      if (!response.ok) throw new Error("scene request failed: " + response.status);
      applyScene(await response.text());
    } catch (error) {
      statusPill.classList.add("is-paused");
      statusPill.classList.remove("is-live");
      statusText.textContent = "HOLD";
      console.error(error);
    } finally {
      inFlight = false;
      if (queued) {
        queued = false;
        refresh();
      }
    }
  }

  function togglePlayback() {
    playing = !playing;
    lastFrame = performance.now();
    updateControls();
    if (!playing) refresh();
  }

  playButton.addEventListener("click", togglePlayback);

  scrubber.addEventListener("input", () => {
    playing = false;
    time = Number(scrubber.value);
    lastFrame = performance.now();
    updateClock();
    updateControls();
    refresh();
  });

  window.addEventListener("keydown", (event) => {
    if (event.code === "Space" && event.target === document.body) {
      event.preventDefault();
      togglePlayback();
    }
  });

  function tick(now) {
    const elapsed = Math.min(0.25, Math.max(0, (now - lastFrame) / 1000));
    lastFrame = now;
    if (playing) {
      time = (time + elapsed) % duration;
      updateClock();
      if (now - lastRefresh > 135) {
        lastRefresh = now;
        refresh();
      }
    }
    requestAnimationFrame(tick);
  }

  requestAnimationFrame(tick);
})();
