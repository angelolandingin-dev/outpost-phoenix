/* View controls for the image lightbox: rotate, flip, zoom, pan.
 *
 * Presentation only. Nothing is re-encoded and no file is written; the picture
 * on screen is the same bytes the app already had.
 *
 * window.OutpostPhotoViewer.{init,open,close,reset}
 */
(function () {
  const view = { rot: 0, flipH: false, flipV: false, zoom: 1, pan: { x: 0, y: 0 } };
  const MAX_ZOOM = 6;
  let els = null;
  let initialized = false;

  function find() {
    return {
      backdrop: document.getElementById("lightboxBackdrop"),
      stage: document.querySelector(".lightbox-stage"),
      img: document.getElementById("lightboxImg"),
      title: document.getElementById("lightboxTitle"),
      zoomLabel: document.getElementById("lbZoomReset"),
    };
  }

  // Size the image in pixels so a quarter turn can be fitted by swapping its
  // measured dimensions. Rotating a percentage-sized box leaves the layout box
  // sideways and the picture spills out of the stage.
  function sizeImage() {
    const img = els && els.img;
    const stage = els && els.stage;
    if (!img || !stage) return;
    const sw = stage.clientWidth - 32;
    const sh = stage.clientHeight - 32;
    const nw = view.nw || img.naturalWidth;
    const nh = view.nh || img.naturalHeight;
    if (sw <= 0 || sh <= 0 || !nw || !nh) return;
    const quarter = Math.abs(view.rot) % 180 !== 0;
    const fit = Math.min(sw / (quarter ? nh : nw), sh / (quarter ? nw : nh), 1);
    img.style.maxWidth = "none";
    img.style.maxHeight = "none";
    img.style.width = Math.round(nw * fit * view.zoom) + "px";
    img.style.height = Math.round(nh * fit * view.zoom) + "px";
  }

  function apply() {
    if (!els || !els.img) return;
    // Keep the angle accumulated: normalising 270 + 90 to 0 makes the browser
    // take the short way back through zero, so the fourth turn spins backwards.
    const rot = view.rot;
    sizeImage();
    els.img.style.transform =
      `translate(${view.pan.x}px, ${view.pan.y}px) rotate(${rot}deg) ` +
      `scale(${view.flipH ? -1 : 1}, ${view.flipV ? -1 : 1})`;
    els.img.classList.toggle("is-zoomed", view.zoom > 1.001);
    if (els.zoomLabel) els.zoomLabel.textContent = Math.round(view.zoom * 100) + "%";
  }

  function reset() {
    view.rot = 0;
    view.flipH = false;
    view.flipV = false;
    view.zoom = 1;
    view.pan = { x: 0, y: 0 };
    view.nw = 0;
    view.nh = 0;
    apply();
  }

  function zoomTo(next) {
    view.zoom = Math.min(MAX_ZOOM, Math.max(0.25, next));
    if (Math.abs(view.zoom - 1) < 0.001) view.pan = { x: 0, y: 0 };
    apply();
  }

  function open(src, title) {
    if (!initialized) init();
    if (!els || !els.img) return;
    els.img.onload = function () {
      view.nw = els.img.naturalWidth;
      view.nh = els.img.naturalHeight;
      apply();
    };
    els.img.src = String(src || "");
    if (els.title) els.title.textContent = title || "Image Preview";
    els.backdrop.classList.remove("hidden");
    reset();
  }

  function close() {
    if (!initialized) init();
    if (els && els.backdrop) els.backdrop.classList.add("hidden");
    if (els && els.img) {
      els.img.onload = null;
      els.img.removeAttribute("src");
      els.img.style.width = "";
      els.img.style.height = "";
      els.img.style.maxWidth = "";
      els.img.style.maxHeight = "";
      els.img.style.transform = "";
      els.img.classList.remove("is-zoomed");
    }
  }

  function isOpen() {
    return !!(els && els.backdrop && !els.backdrop.classList.contains("hidden"));
  }

  function bind(btn, fn) {
    const el = document.getElementById(btn);
    if (el) el.onclick = fn;
  }

  function init() {
    if (initialized) return;
    els = find();
    if (!els.backdrop || !els.stage || !els.img) return;
    initialized = true;

    const turn = (delta) => { view.rot += delta; view.pan = { x: 0, y: 0 }; apply(); };
    bind("lbRotL", () => turn(-90));
    bind("lbRotR", () => turn(90));
    bind("lbFlipH", () => { view.flipH = !view.flipH; apply(); });
    bind("lbFlipV", () => { view.flipV = !view.flipV; apply(); });
    bind("lbZoomIn", () => zoomTo(view.zoom * 1.25));
    bind("lbZoomOut", () => zoomTo(view.zoom / 1.25));
    bind("lbZoomReset", () => { zoomTo(1); view.pan = { x: 0, y: 0 }; apply(); });
    bind("lbReset", () => reset());
    window.addEventListener("resize", () => { if (isOpen()) apply(); });

    const stage = els.stage;
    let drag = null;
    stage.addEventListener("pointerdown", (e) => {
      if (e.button !== 0 || view.zoom <= 1.001) return;
      drag = { x: e.clientX - view.pan.x, y: e.clientY - view.pan.y };
      try { stage.setPointerCapture(e.pointerId); } catch (_) {}
      stage.classList.add("is-dragging");
    });
    stage.addEventListener("pointermove", (e) => {
      if (!drag) return;
      view.pan = { x: e.clientX - drag.x, y: e.clientY - drag.y };
      apply();
    });
    const endDrag = () => {
      drag = null;
      stage.classList.remove("is-dragging");
    };
    stage.addEventListener("pointerup", endDrag);
    stage.addEventListener("pointercancel", endDrag);
    stage.addEventListener("dblclick", () => {
      zoomTo(view.zoom > 1.001 ? 1 : 2);
      if (view.zoom <= 1.001) view.pan = { x: 0, y: 0 };
      apply();
    });
    stage.addEventListener(
      "wheel",
      (e) => {
        if (!isOpen()) return;
        e.preventDefault();
        zoomTo(view.zoom * (e.deltaY < 0 ? 1.12 : 1 / 1.12));
      },
      { passive: false }
    );

    document.addEventListener("keydown", (e) => {
      if (!isOpen()) return;
      if (e.ctrlKey || e.metaKey || e.altKey) return;
      const k = e.key.toLowerCase();
      if (k === "r") { view.rot += e.shiftKey ? -90 : 90; view.pan = { x: 0, y: 0 }; apply(); }
      else if (k === "escape") {
        const ctxMenu = document.getElementById("contextMenu");
        if (ctxMenu && !ctxMenu.classList.contains("hidden")) return;
        e.stopPropagation();
        e.stopImmediatePropagation();
        close();
      }
      else if (k === "h") { view.flipH = !view.flipH; apply(); }
      else if (k === "v") { view.flipV = !view.flipV; apply(); }
      else if (k === "+" || k === "=") zoomTo(view.zoom * 1.25);
      else if (k === "-") zoomTo(view.zoom / 1.25);
      else if (k === "0") { zoomTo(1); view.pan = { x: 0, y: 0 }; apply(); }
      else return;
      e.preventDefault();
    }, true);
  }

  window.OutpostPhotoViewer = {
    init,
    open,
    close,
    reset,
    zoomTo,
    _view: () => ({ ...view, pan: { ...view.pan } }),
    _apply: apply,
  };
})();
