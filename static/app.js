(() => {
  const app = document.querySelector("#previzApp");
  if (!app) return;

  const rows = Array.from(app.querySelectorAll(".shot-row"));
  const motionStops = Array.from(app.querySelectorAll("[data-jump]"));
  const toast = document.querySelector("#toast");
  let toastTimer = 0;
  let currentIndex = 0;

  const showToast = (message) => {
    if (!toast) return;
    window.clearTimeout(toastTimer);
    toast.textContent = message;
    toast.classList.add("is-visible");
    toastTimer = window.setTimeout(() => toast.classList.remove("is-visible"), 2600);
  };

  const selectShot = (index, options = {}) => {
    if (!rows.length) return;
    const next = (index + rows.length) % rows.length;
    currentIndex = next;
    const row = rows[next];
    const code = row.dataset.shot;

    rows.forEach((item) => {
      const selected = item === row;
      item.classList.toggle("is-selected", selected);
      item.setAttribute("aria-selected", String(selected));
    });

    motionStops.forEach((stop) => {
      stop.classList.toggle("is-current", stop.dataset.jump === code);
    });

    app.dataset.selected = code;
    if (options.scroll) {
      row.scrollIntoView({ behavior: "smooth", block: "nearest", inline: "nearest" });
    }
    if (options.focus) {
      row.focus({ preventScroll: true });
    }
    if (options.announce) {
      showToast(`${code} · ${row.querySelector(".cell-caption strong")?.textContent || ""}`);
    }
  };

  rows.forEach((row, index) => {
    row.addEventListener("click", () => selectShot(index));
    row.addEventListener("keydown", (event) => {
      if (event.key === "Enter" || event.key === " ") {
        event.preventDefault();
        selectShot(index, { focus: true });
      }
      if (event.key === "ArrowDown") {
        event.preventDefault();
        selectShot(index + 1, { scroll: true, focus: true });
      }
      if (event.key === "ArrowUp") {
        event.preventDefault();
        selectShot(index - 1, { scroll: true, focus: true });
      }
    });
  });

  motionStops.forEach((stop) => {
    stop.addEventListener("click", () => {
      const index = rows.findIndex((row) => row.dataset.shot === stop.dataset.jump);
      if (index >= 0) selectShot(index, { scroll: true, announce: true });
    });
  });

  document.querySelector("#previousShot")?.addEventListener("click", () => {
    selectShot(currentIndex - 1, { scroll: true, announce: true });
  });

  document.querySelector("#nextShot")?.addEventListener("click", () => {
    selectShot(currentIndex + 1, { scroll: true, announce: true });
  });

  app.querySelectorAll("[data-toggle]").forEach((button) => {
    button.addEventListener("click", () => {
      const enabled = !button.classList.contains("is-active");
      button.classList.toggle("is-active", enabled);
      button.setAttribute("aria-pressed", String(enabled));
      app.classList.toggle(`has-no-${button.dataset.toggle}`, !enabled);
    });
  });

  const csvCell = (value) => `"${String(value ?? "").replaceAll('"', '""').replaceAll(/\s+/g, " ").trim()}"`;

  document.querySelector("#exportButton")?.addEventListener("click", () => {
    const header = ["镜号", "标题", "时长", "镜头运动", "入画方向", "出画方向", "遮挡关系", "连续性"];
    const lines = rows.map((row) => {
      const code = row.dataset.shot;
      const title = row.querySelector(".board-frame")?.parentElement.querySelector(".cell-caption strong")?.textContent || "";
      const duration = row.querySelector(".rail-duration")?.textContent || "";
      const movement = row.querySelector(".rail-direction")?.textContent || "";
      const axis = row.querySelector(".axis-readout")?.textContent?.replace(/\s*\/\s*/, " / ") || "";
      const [entry, exit] = axis.split(" / ");
      const occlusion = row.querySelector(".previz-caption small")?.textContent || "";
      const continuity = row.querySelector(".continuity-tag")?.textContent || "";
      return [code, title, duration, movement, entry || "", exit || "", occlusion, continuity].map(csvCell).join(",");
    });

    const blob = new Blob([`\uFEFF${header.map(csvCell).join(",")}\n${lines.join("\n")}`], {
      type: "text/csv;charset=utf-8",
    });
    const link = document.createElement("a");
    link.href = URL.createObjectURL(blob);
    link.download = "scene-12-previz-shotlist.csv";
    document.body.append(link);
    link.click();
    link.remove();
    window.setTimeout(() => URL.revokeObjectURL(link.href), 1000);
    showToast("对照表已导出 · 6 个镜头按镜号排序");
  });

  selectShot(0);
})();
