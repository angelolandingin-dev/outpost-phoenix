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
  let galleryState = { items: [], index: 0, onChange: null };

  function find() {
    return {
      backdrop: document.getElementById("lightboxBackdrop"),
      stage: document.querySelector(".lightbox-stage"),
      img: document.getElementById("lightboxImg"),
      title: document.getElementById("lightboxTitle"),
      counter: document.getElementById("lbCounter"),
      prevBtn: document.getElementById("lbPrev"),
      nextBtn: document.getElementById("lbNext"),
      zoomLabel: document.getElementById("lbZoomReset"),
    };
  }

  function updateGalleryUI() {
    if (!els) return;
    const total = galleryState.items.length;
    const multi = total > 1;
    if (els.prevBtn) els.prevBtn.classList.toggle("hidden", !multi);
    if (els.nextBtn) els.nextBtn.classList.toggle("hidden", !multi);
    if (els.counter) {
      els.counter.classList.toggle("hidden", !multi);
      if (multi) els.counter.textContent = `${galleryState.index + 1} / ${total}`;
    }
  }

  function loadCurrent(src, title) {
    if (!els || !els.img) return;
    els.img.onload = function () {
      view.nw = els.img.naturalWidth;
      view.nh = els.img.naturalHeight;
      apply();
    };
    els.img.src = String(src || "");
    if (els.title) els.title.textContent = title || "Image Preview";
    reset();
  }

  function step(delta) {
    const total = galleryState.items.length;
    if (total <= 1) return;
    galleryState.index = (galleryState.index + delta + total) % total;
    const item = galleryState.items[galleryState.index];
    if (!item) return;
    loadCurrent(item.src, item.title);
    updateGalleryUI();
    if (typeof galleryState.onChange === "function") {
      try { galleryState.onChange(item, galleryState.index); } catch (_) {}
    }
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

  function open(src, title, gallery) {
    if (!initialized) init();
    if (!els || !els.img) return;
    if (gallery && Array.isArray(gallery.items) && gallery.items.length) {
      const idx = Math.max(0, Math.min(gallery.items.length - 1, Number(gallery.index || 0)));
      galleryState = {
        items: gallery.items,
        index: idx,
        onChange: typeof gallery.onChange === "function" ? gallery.onChange : null,
      };
    } else {
      galleryState = { items: [], index: 0, onChange: null };
    }
    const activeItem = galleryState.items[galleryState.index];
    els.backdrop.classList.remove("hidden");
    loadCurrent(activeItem ? activeItem.src : src, activeItem ? activeItem.title : title);
    updateGalleryUI();
  }

  function close() {
    if (!initialized) init();
    galleryState = { items: [], index: 0, onChange: null };
    updateGalleryUI();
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
    bind("lbPrev", (e) => { e.stopPropagation(); step(-1); });
    bind("lbNext", (e) => { e.stopPropagation(); step(1); });
    window.addEventListener("resize", () => { if (isOpen()) apply(); });

    const stage = els.stage;
    let drag = null;
    stage.addEventListener("pointerdown", (e) => {
      if (e.target && e.target.closest && e.target.closest(".lb-nav")) return;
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
      const ae = document.activeElement;
      if (ae && (ae.tagName === "INPUT" || ae.tagName === "TEXTAREA" || ae.isContentEditable)) return;
      const k = e.key.toLowerCase();
      if (e.key === "ArrowLeft") {
        if (galleryState.items.length > 1) step(-1);
        else return;
      }
      else if (e.key === "ArrowRight") {
        if (galleryState.items.length > 1) step(1);
        else return;
      }
      else if (k === "r") { view.rot += e.shiftKey ? -90 : 90; view.pan = { x: 0, y: 0 }; apply(); }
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
