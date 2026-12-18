/* On-site image editor for queued attachments.
 *
 * Plain DOM + canvas, no dependencies and no build step, because the whole
 * frontend is served as static files by Wails.
 *
 * window.OutpostImageEditor.open({ dataUrl, name, maxEdge }) -> Promise<Blob|null>
 * Resolves with the edited image, or null when the user cancels.
 */
(function () {
  const QUALITY = 0.85;
  const MIN_CROP_PX = 24;
  const MAX_ZOOM = 8;
  const RATIOS = [
    { id: "free", label: "Free" },
    { id: "orig", label: "Original" },
    { id: "sq", label: "1:1", v: 1 },
    { id: "43", label: "4:3", v: 4 / 3 },
    { id: "34", label: "3:4", v: 3 / 4 },
    { id: "169", label: "16:9", v: 16 / 9 },
    { id: "916", label: "9:16", v: 9 / 16 },
  ];
  const HANDLES = ["nw", "n", "ne", "e", "se", "s", "sw", "w"];

  let ui = null;
  let s = null;

  function el(tag, cls, html) {
    const n = document.createElement(tag);
    if (cls) n.className = cls;
    if (html != null) n.innerHTML = html;
    return n;
  }

  function fmtBytes(n) {
    if (!n) return "";
    if (n < 1024) return n + " B";
    if (n < 1024 * 1024) return Math.round(n / 1024) + " KB";
    return (n / (1024 * 1024)).toFixed(1) + " MB";
  }

  function extFormat(name) {
    const ext = String(name || "").split(".").pop().toLowerCase();
    if (ext === "jpg" || ext === "jpeg") return { type: "image/jpeg", ext: "jpg" };
    if (ext === "webp") return { type: "image/webp", ext: "webp" };
    if (ext === "png") return { type: "image/png", ext: "png" };
    return { type: "image/png", ext: "png" };
  }

  async function decode(dataUrl) {
    const blob = await (await fetch(dataUrl)).blob();
    try {
      return await createImageBitmap(blob, { imageOrientation: "from-image" });
    } catch (_) {
      return await createImageBitmap(blob);
    }
  }

  /* Bounding box of the rotated image, in source pixels. Cropping, zooming and
   * exporting all work in this space so preview and output stay identical. */
  function bboxOf(natural, rot, fine) {
    const rad = ((rot + fine) * Math.PI) / 180;
    const c = Math.abs(Math.cos(rad));
    const n = Math.abs(Math.sin(rad));
    const w = natural.w;
    const h = natural.h;
    return { w: Math.max(1, Math.round(w * c + h * n)), h: Math.max(1, Math.round(w * n + h * c)) };
  }

  function bbox() {
    return bboxOf(s.natural, s.rot, s.fine);
  }

  /* The crop rect that covers the same pixels after a quarter turn. */
  function rotRect(rect, dir, bb) {
    return dir > 0
      ? { x: bb.h - (rect.y + rect.h), y: rect.x, w: rect.h, h: rect.w }
      : { x: rect.y, y: bb.w - (rect.x + rect.w), w: rect.h, h: rect.w };
  }

  function flipRect(rect, axis, bb) {
    return axis === "h"
      ? { x: bb.w - (rect.x + rect.w), y: rect.y, w: rect.w, h: rect.h }
      : { x: rect.x, y: bb.h - (rect.y + rect.h), w: rect.w, h: rect.h };
  }

  function ratioValue() {
    if (s.ratio === "free") return 0;
    if (s.ratio === "orig") return s.natural.w / s.natural.h;
    const r = RATIOS.find((x) => x.id === s.ratio);
    return r && r.v ? r.v : 0;
  }

  function clampCrop(rect, bb, viewScale) {
    const vs = viewScale || (s && s.viewScale) || 1;
    const minW = Math.min(bb.w, Math.max(MIN_CROP_PX, 8 / vs));
    const minH = Math.min(bb.h, Math.max(MIN_CROP_PX, 8 / vs));
    let w = Math.min(Math.max(2, rect.w), bb.w);
    let h = Math.min(Math.max(2, rect.h), bb.h);
    if (w < minW && bb.w >= minW) w = minW;
    if (h < minH && bb.h >= minH) h = minH;
    const x = Math.min(Math.max(0, rect.x), bb.w - w);
    const y = Math.min(Math.max(0, rect.y), bb.h - h);
    return { x: Math.round(x), y: Math.round(y), w: Math.round(w), h: Math.round(h) };
  }

  function fullCrop(bb) {
    return { x: 0, y: 0, w: bb.w, h: bb.h };
  }

  /* Fits the largest rect of the active ratio inside the bbox, centered. */
  function fitRatio(bb) {
    const r = ratioValue();
    if (!r) return { x: 0, y: 0, w: bb.w, h: bb.h };
    let w = bb.w;
    let h = Math.round(w / r);
    if (h > bb.h) {
      h = bb.h;
      w = Math.round(h * r);
    }
    return { x: Math.round((bb.w - w) / 2), y: Math.round((bb.h - h) / 2), w, h };
  }

  // ---- history -----------------------------------------------------------
  function snapshot() {
    return {
      rot: s.rot,
      fine: s.fine,
      flipH: s.flipH,
      flipV: s.flipV,
      ratio: s.ratio,
      crop: s.crop ? { ...s.crop } : null,
      zoom: s.zoom,
      pan: { ...s.pan },
    };
  }

  function pushHistory(snap) {
    if (!snap && s.fineGestureSnap) commitFineGesture();
    s.history.push(snap || snapshot());
    if (s.history.length > 40) s.history.shift();
    s.future = [];
    updateButtons();
  }

  function commitFineGesture() {
    if (!s || !s.fineGestureSnap) return;
    const snap = s.fineGestureSnap;
    s.fineGestureSnap = null;
    if (
      snap.fine !== s.fine ||
      !snap.crop ||
      snap.crop.x !== s.crop.x ||
      snap.crop.y !== s.crop.y ||
      snap.crop.w !== s.crop.w ||
      snap.crop.h !== s.crop.h
    ) {
      pushHistory(snap);
    }
  }

  function restore(snap) {
    s.rot = snap.rot;
    s.fine = snap.fine;
    s.flipH = snap.flipH;
    s.flipV = snap.flipV;
    s.ratio = snap.ratio;
    s.crop = snap.crop ? { ...snap.crop } : null;
    s.zoom = snap.zoom;
    s.pan = { ...snap.pan };
    s.crop = clampCrop(s.crop || fullCrop(bbox()), bbox());
    syncControls();
    render();
  }

  function undo() {
    commitFineGesture();
    if (!s.history.length) return;
    s.future.push(snapshot());
    restore(s.history.pop());
  }

  function redo() {
    commitFineGesture();
    if (!s.future.length) return;
    s.history.push(snapshot());
    restore(s.future.pop());
  }

  // ---- transforms --------------------------------------------------------
  /* Quarter turns carry the crop along instead of dropping it. */
  function rotate(dir) {
    pushHistory();
    const bb = bbox();
    const next = rotRect(s.crop, dir, bb);
    s.rot = (s.rot + (dir > 0 ? 90 : 270)) % 360;
    const nb = bbox();
    s.crop = clampCrop(next, nb);
    if (s.ratio !== "free") s.crop = fitRatio(nb);
    render();
  }

  function flip(axis) {
    pushHistory();
    const bb = bbox();
    const next = flipRect(s.crop, axis, bb);
    if (axis === "h") s.flipH = !s.flipH;
    else s.flipV = !s.flipV;
    s.crop = clampCrop(next, bb);
    render();
  }

  function setFine(value) {
    const bb = bbox();
    const center = { x: s.crop.x + s.crop.w / 2, y: s.crop.y + s.crop.h / 2 };
    s.fine = value;
    const nb = bbox();
    const scale = Math.min(nb.w / bb.w, nb.h / bb.h);
    const w = Math.max(2, Math.round(s.crop.w * scale));
    const h = Math.max(2, Math.round(s.crop.h * scale));
    s.crop = clampCrop({ x: Math.round(center.x * (nb.w / bb.w) - w / 2), y: Math.round(center.y * (nb.h / bb.h) - h / 2), w, h }, nb);
    render();
  }

  function setRatio(id) {
    pushHistory();
    s.ratio = id;
    s.crop = fitRatio(bbox());
    syncControls();
    render();
  }

  function resetAll() {
    pushHistory();
    s.rot = 0;
    s.fine = 0;
    s.flipH = false;
    s.flipV = false;
    s.ratio = "free";
    s.zoom = 1;
    s.pan = { x: 0, y: 0 };
    s.crop = fullCrop(bbox());
    syncControls();
    render();
  }

  // ---- drawing -----------------------------------------------------------
  function paint(ctx, bb, scale, dx, dy) {
    ctx.save();
    ctx.translate(dx + (bb.w / 2) * scale, dy + (bb.h / 2) * scale);
    ctx.scale(scale, scale);
    ctx.rotate(((s.rot + s.fine) * Math.PI) / 180);
    ctx.scale(s.flipH ? -1 : 1, s.flipV ? -1 : 1);
    ctx.drawImage(s.bmp, -s.natural.w / 2, -s.natural.h / 2, s.natural.w, s.natural.h);
    ctx.restore();
  }

  /* One place computes the picture's screen box. Rendering, zoom anchoring and
   * pan clamping all read it, so a wheel tick and the following redraw cannot
   * disagree about where the picture sits. */
  function geom() {
    const stage = ui.stage;
    const cw = stage.clientWidth || 640;
    const ch = stage.clientHeight || 420;
    const bb = bbox();
    // Keep the picture clear of the floating dock at the bottom.
    const workH = Math.max(120, ch - 74);
    const fit = Math.min(Math.max(1, cw - 24) / bb.w, Math.max(1, workH - 24) / bb.h);
    const scale = fit * s.zoom;
    return {
      cw,
      ch,
      workH,
      bb,
      scale,
      baseX: (cw - bb.w * scale) / 2,
      baseY: (workH - bb.h * scale) / 2,
    };
  }

  function clampPan(g) {
    const mx = Math.max(0, (g.bb.w * g.scale - g.cw) / 2);
    const my = Math.max(0, (g.bb.h * g.scale - g.workH) / 2);
    s.pan = {
      x: Math.min(mx, Math.max(-mx, s.pan.x)),
      y: Math.min(my, Math.max(-my, s.pan.y)),
    };
  }

  function render() {
    if (!ui || !s) return;
    const stage = ui.stage;
    const cw = stage.clientWidth || 640;
    const ch = stage.clientHeight || 420;
    const dpr = window.devicePixelRatio || 1;
    const canvas = ui.canvas;
    canvas.width = Math.round(cw * dpr);
    canvas.height = Math.round(ch * dpr);
    canvas.style.width = cw + "px";
    canvas.style.height = ch + "px";
    const ctx = canvas.getContext("2d");
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx.clearRect(0, 0, cw, ch);

    const bb = bbox();
    const g = geom();
    s.viewScale = g.scale;
    const originX = g.baseX + s.pan.x;
    const originY = g.baseY + s.pan.y;
    s.origin = { x: originX, y: originY };
    s.bb = bb;

    ctx.imageSmoothingQuality = "high";
    paint(ctx, bb, s.viewScale, originX, originY);

    const crop = s.crop;
    ui.crop.style.left = originX + crop.x * s.viewScale + "px";
    ui.crop.style.top = originY + crop.y * s.viewScale + "px";
    ui.crop.style.width = crop.w * s.viewScale + "px";
    ui.crop.style.height = crop.h * s.viewScale + "px";
    ui.crop.classList.toggle("ed-crop--full", crop.x <= 0 && crop.y <= 0 && crop.w >= bb.w - 1 && crop.h >= bb.h - 1);

    const out = outputSize(crop);
    ui.readout.textContent = out.w + " × " + out.h;
    ui.angle.textContent = (s.rot + s.fine).toFixed(s.fine % 1 === 0 ? 0 : 1) + "°";
    ui.fineVal.textContent = s.fine.toFixed(1) + "°";
    ui.zoomLabel.textContent = Math.round(s.zoom * 100) + "%";
    updateButtons();
    scheduleEstimate();
  }

  function outputSize(crop) {
    const outScale = Math.min(1, s.outMaxEdge / Math.max(crop.w, crop.h));
    return { w: Math.max(1, Math.round(crop.w * outScale)), h: Math.max(1, Math.round(crop.h * outScale)), scale: outScale };
  }

  function stateKey() {
    const c = s.crop;
    return [s.rot, s.fine, s.flipH ? 1 : 0, s.flipV ? 1 : 0, c.x, c.y, c.w, c.h, s.outMaxEdge, s.fmt.type].join("|");
  }

  function drawExport() {
    const bb = bbox();
    const crop = s.crop;
    const out = outputSize(crop);
    const canvas = document.createElement("canvas");
    canvas.width = out.w;
    canvas.height = out.h;
    const ctx = canvas.getContext("2d");
    ctx.imageSmoothingQuality = "high";
    if (s.fmt.type === "image/jpeg") {
      ctx.fillStyle = "#ffffff";
      ctx.fillRect(0, 0, out.w, out.h);
    }
    paint(ctx, bb, out.scale, -crop.x * out.scale, -crop.y * out.scale);
    return canvas;
  }

  // Encoding is the slow part of the editor, and toBlob is the slow way to do
  // it: for a 12 MP frame it takes ~1.3 s against ~0.28 s for toDataURL, then
  // ~25 ms to turn the data URL back into a blob on save.
  function encodeUrl() {
    const canvas = drawExport();
    try {
      const url = canvas.toDataURL(s.fmt.type, QUALITY);
      const comma = url.indexOf(",");
      const b64 = comma >= 0 ? url.slice(comma + 1) : "";
      const pad = b64.endsWith("==") ? 2 : b64.endsWith("=") ? 1 : 0;
      return { url, size: Math.floor((b64.length * 3) / 4) - pad };
    } catch (err) {
      return null;
    }
  }

  function utf8Of(b64) {
    const bin = atob(b64);
    const bytes = new Uint8Array(bin.length);
    for (let i = 0; i < bin.length; i += 1) bytes[i] = bin.charCodeAt(i);
    return bytes;
  }

  async function urlToBlob(url) {
    const comma = String(url || "").indexOf(",");
    if (comma < 0) return null;
    const meta = url.slice(5, comma);
    const b64 = url.slice(comma + 1);
    try {
      const res = await fetch(url);
      if (res.ok) return await res.blob();
    } catch (err) {
      /* data: URLs can be refused; the atob path below always works. */
    }
    return new Blob([utf8Of(b64)], { type: meta });
  }

  /* The size label lags the last edit instead of blocking every drag frame.
   * A frame smaller than the export canvas is not worth encoding twice, so the
   * data URL is kept and save reuses it instead of encoding again. */
  function scheduleEstimate() {
    if (!s) return;
    if (ui && ui.size) ui.size.classList.add("is-busy");
    clearTimeout(s.estimateTimer);
    s.estimateTimer = setTimeout(async () => {
      if (!s) return;
      const key = stateKey();
      if (s.estimateKey === key) {
        if (ui && ui.size) ui.size.classList.remove("is-busy");
        return;
      }
      const out = encodeUrl();
      if (!s || !out) return;
      s.estimateUrl = out.url;
      s.estimateSize = out.size;
      s.estimateKey = key;
      if (ui && ui.size) {
        ui.size.textContent = fmtBytes(out.size);
        ui.size.classList.remove("is-busy");
      }
    }, 220);
  }

  // ---- interaction -------------------------------------------------------
  function stagePoint(ev) {
    const r = ui.stage.getBoundingClientRect();
    return { x: ev.clientX - r.left, y: ev.clientY - r.top };
  }

  function toBBox(px, py) {
    return { x: (px - s.origin.x) / s.viewScale, y: (py - s.origin.y) / s.viewScale };
  }

  function onStageDown(ev) {
    if (ev.button !== 0) return;
    if (ev.target.closest && ev.target.closest(".ed-hud, .ed-x, .ed-dock")) return;
    const p = stagePoint(ev);
    try {
      ui.stage.setPointerCapture(ev.pointerId);
    } catch (_) {}
    const bb = bbox();
    const isFullCrop = s.crop.x <= 0 && s.crop.y <= 0 && s.crop.w >= bb.w - 1 && s.crop.h >= bb.h - 1;
    const isHandle = !!(ev.target.dataset && ev.target.dataset.dir);
    const isCropBody = ev.target === ui.crop || !!(ev.target.closest && ev.target.closest(".ed-crop"));
    const mode = isHandle ? "resize" : (isCropBody && !(isFullCrop && s.zoom > 1.001) ? "move" : "pan");
    const b = toBBox(p.x, p.y);
    s.drag = {
      mode,
      dir: ev.target.dataset ? ev.target.dataset.dir : "",
      startX: p.x,
      startY: p.y,
      pan: { ...s.pan },
      box: toBBox(p.x, p.y),
      crop: { ...s.crop },
      start: { x: b.x, y: b.y },
      pointerId: ev.pointerId,
      pushed: false,
    };
    if (mode !== "pan" || s.zoom > 1.001) ev.preventDefault();
  }

  function onStageMove(ev) {
    if (!s || !s.drag) return;
    const p = stagePoint(ev);
    const d = s.drag;
    if (!d.pushed && (Math.abs(p.x - d.startX) > 2 || Math.abs(p.y - d.startY) > 2)) {
      if (d.mode !== "pan") pushHistory();
      d.pushed = true;
    }
    if (d.mode === "pan") {
      if (s.zoom <= 1.001) return;
      s.pan = { x: d.pan.x + (p.x - d.startX), y: d.pan.y + (p.y - d.startY) };
      clampPan(geom());
      render();
      return;
    }
    const bb = bbox();
    const cur = toBBox(p.x, p.y);
    if (d.mode === "move") {
      const dx = cur.x - d.start.x;
      const dy = cur.y - d.start.y;
      s.crop = clampCrop({ x: d.crop.x + dx, y: d.crop.y + dy, w: d.crop.w, h: d.crop.h }, bb);
      render();
      return;
    }
    s.crop = resizeCrop(d.crop, d.dir, cur, bb);
    render();
  }

  function onStageUp() {
    if (!s || !s.drag) return;
    const id = s.drag.pointerId;
    s.drag = null;
    try {
      ui.stage.releasePointerCapture(id);
    } catch (_) {}
  }

  function resizeCrop(start, dir, cur, bb) {
    let x = start.x;
    let y = start.y;
    let w = start.w;
    let h = start.h;
    let x2 = start.x + start.w;
    let y2 = start.y + start.h;
    if (dir.includes("w")) x = Math.min(cur.x, x2 - 2);
    if (dir.includes("e")) x2 = Math.max(cur.x, x + 2);
    if (dir.includes("n")) y = Math.min(cur.y, y2 - 2);
    if (dir.includes("s")) y2 = Math.max(cur.y, y + 2);
    w = x2 - x;
    h = y2 - y;

    const ratio = ratioValue();
    if (ratio) {
      const anchorRight = dir.includes("w");
      const anchorBottom = dir.includes("n");
      if (dir === "n" || dir === "s") w = h * ratio;
      else if (dir === "e" || dir === "w") h = w / ratio;
      else {
        if (w / h > ratio) w = h * ratio;
        else h = w / ratio;
      }
      if (anchorRight) x = x2 - w;
      if (anchorBottom) y = y2 - h;
      if (dir === "n" || dir === "s") x = start.x + (start.w - w) / 2;
      if (dir === "e" || dir === "w") y = start.y + (start.h - h) / 2;
    }
    return clampCrop({ x, y, w, h }, bb);
  }

  /* Zoom so the point under the pointer stays under the pointer. */
  function zoomAt(next, px, py) {
    if (!s) return;
    const before = geom();
    const sx = (px - before.baseX - s.pan.x) / before.scale;
    const sy = (py - before.baseY - s.pan.y) / before.scale;
    s.zoom = Math.min(MAX_ZOOM, Math.max(1, next));
    if (s.zoom <= 1.001) {
      s.zoom = 1;
      s.pan = { x: 0, y: 0 };
      render();
      return;
    }
    const after = geom();
    s.pan = { x: px - sx * after.scale - after.baseX, y: py - sy * after.scale - after.baseY };
    clampPan(after);
    render();
  }

  function onWheel(ev) {
    if (!s) return;
    ev.preventDefault();
    const p = stagePoint(ev);
    zoomAt(s.zoom * (ev.deltaY < 0 ? 1.15 : 1 / 1.15), p.x, p.y);
  }

  function nudge(dx, dy) {
    const bb = bbox();
    pushHistory();
    s.crop = clampCrop({ x: s.crop.x + dx, y: s.crop.y + dy, w: s.crop.w, h: s.crop.h }, bb);
    render();
  }

  function onKey(ev) {
    if (!s) return;
    const confirmEl = document.getElementById("confirmBackdrop");
    if (confirmEl && !confirmEl.classList.contains("hidden")) return;
    const mod = ev.ctrlKey || ev.metaKey;
    if (ev.key === "Escape") {
      ev.preventDefault();
      ev.stopPropagation();
      ev.stopImmediatePropagation();
      if (!ui.menu.classList.contains("hidden")) {
        ui.menu.classList.add("hidden");
        return;
      }
      close(false);
    } else if (mod && ev.key.toLowerCase() === "z" && !ev.shiftKey) {
      ev.preventDefault();
      undo();
    } else if (mod && (ev.key.toLowerCase() === "y" || (ev.key.toLowerCase() === "z" && ev.shiftKey))) {
      ev.preventDefault();
      redo();
    } else if (mod && ev.key === "Enter") {
      ev.preventDefault();
      save();
    } else if (!mod && ev.key.toLowerCase() === "r") {
      ev.preventDefault();
      rotate(ev.shiftKey ? -1 : 1);
    } else if (!mod && ev.key.toLowerCase() === "h") {
      ev.preventDefault();
      flip("h");
    } else if (!mod && ev.key.toLowerCase() === "v") {
      ev.preventDefault();
      flip("v");
    } else if (!mod && (ev.key === "+" || ev.key === "=")) {
      ev.preventDefault();
      setZoom(s.zoom * 1.25);
    } else if (!mod && ev.key === "-") {
      ev.preventDefault();
      setZoom(s.zoom / 1.25);
    } else if (!mod && ev.key === "0") {
      ev.preventDefault();
      setZoom(1);
    } else if (ev.key.startsWith("Arrow")) {
      ev.preventDefault();
      const step = ev.shiftKey ? 10 : 1;
      if (ev.key === "ArrowLeft") nudge(-step, 0);
      if (ev.key === "ArrowRight") nudge(step, 0);
      if (ev.key === "ArrowUp") nudge(0, -step);
      if (ev.key === "ArrowDown") nudge(0, step);
    }
  }

  // ---- chrome ------------------------------------------------------------
  function icon(path) {
    return '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">' + path + "</svg>";
  }

  function build() {
    const back = el("div", "modal-backdrop ed-backdrop hidden");
    const modal = el("div", "modal ed-modal");
    modal.setAttribute("role", "dialog");
    modal.setAttribute("aria-modal", "true");
    modal.setAttribute("aria-label", "Image Editor");
    modal.innerHTML = `
      <div class="ed-stage">
        <canvas class="ed-canvas"></canvas>
        <div class="ed-crop">
          ${HANDLES.map((d) => `<span class="ed-handle" data-dir="${d}"></span>`).join("")}
          <span class="ed-grid"></span>
        </div>
        <div class="ed-hud">
          <span class="ed-name"></span>
          <span class="ed-sub">
            <span class="ed-readout"></span>
            <span class="ed-dot">·</span>
            <span class="ed-size"></span>
            <span class="ed-angle"></span>
          </span>
        </div>
        <button type="button" class="ed-x" data-ed="close" title="Close (Esc)">✕</button>
      </div>
      <div class="ed-dock">
        <div class="ed-group">
          <button type="button" class="ed-tool" data-ed="rotl" title="Rotate left 90° (Shift+R)">${icon('<path d="M3 12a9 9 0 1 0 3-6.7"/><path d="M3 4v5h5"/>')}</button>
          <button type="button" class="ed-tool" data-ed="rotr" title="Rotate right 90° (R)">${icon('<path d="M21 12a9 9 0 1 1-3-6.7"/><path d="M21 4v5h-5"/>')}</button>
        </div>
        <div class="ed-group">
          <button type="button" class="ed-tool" data-ed="fliph" title="Flip horizontal (H)">${icon('<path d="M12 3v18"/><path d="M8 7 3 12l5 5z"/><path d="M16 7l5 5-5 5z"/>')}</button>
          <button type="button" class="ed-tool" data-ed="flipv" title="Flip vertical (V)">${icon('<path d="M3 12h18"/><path d="M7 8 12 3l5 5z"/><path d="M7 16l5 5 5-5z"/>')}</button>
        </div>
        <span class="ed-vsep"></span>
        <div class="ed-group">
          <button type="button" class="ed-tool" data-ed="undo" title="Undo (Ctrl+Z)">${icon('<path d="M9 4 3 10l6 6"/><path d="M3 10h11a5 5 0 0 1 0 10h-5"/>')}</button>
          <button type="button" class="ed-tool" data-ed="redo" title="Redo (Ctrl+Shift+Z)">${icon('<path d="m15 4 6 6-6 6"/><path d="M21 10H10a5 5 0 0 0 0 10h5"/>')}</button>
          <button type="button" class="ed-chip ed-reset-chip" data-ed="reset" title="Reset rotation, flips, crop and zoom">Reset</button>
        </div>
        <span class="ed-vsep"></span>
        <span class="ed-ratiowrap">
          <button type="button" class="ed-chip" data-ed="ratio" title="Crop ratio">
            <span class="ed-ratio-label">Free</span>
            ${icon('<path d="m6 9 6 6 6-6"/>')}
          </button>
          <div class="ed-menu hidden">
            ${RATIOS.map(
              (r) => `<button type="button" data-ratio="${r.id}"><span>${r.label}</span><span class="ed-menu-check">✓</span></button>`
            ).join("")}
          </div>
        </span>
        <div class="ed-zoomgroup">
          <button type="button" data-ed="zoom-out" title="Zoom out (-)">−</button>
          <button type="button" class="ed-zoomval" data-ed="zoom-reset" title="Reset zoom (0)">100%</button>
          <button type="button" data-ed="zoom-in" title="Zoom in (+)">+</button>
        </div>
        <span class="ed-vsep"></span>
        <div class="ed-straighten">
          <input type="range" class="ed-fine-range" min="-15" max="15" step="0.1" value="0" title="Straighten" />
          <button type="button" class="ed-fine-value" data-ed="fine-reset" title="Back to 0°">0.0°</button>
        </div>
        <span class="ed-vsep"></span>
        <button type="button" class="btn-ghost" data-ed="cancel">Cancel</button>
        <button type="button" class="btn-primary" data-ed="save">Attach edited</button>
      </div>`;
    back.appendChild(modal);
    document.querySelectorAll(".ed-backdrop").forEach((old) => old.remove());
    document.body.appendChild(back);

    ui = {
      back,
      modal,
      stage: modal.querySelector(".ed-stage"),
      canvas: modal.querySelector(".ed-canvas"),
      crop: modal.querySelector(".ed-crop"),
      readout: modal.querySelector(".ed-readout"),
      size: modal.querySelector(".ed-size"),
      angle: modal.querySelector(".ed-angle"),
      zoomLabel: modal.querySelector(".ed-zoomval"),
      ratioBtn: modal.querySelector("[data-ed=ratio]"),
      ratioLabel: modal.querySelector(".ed-ratio-label"),
      menu: modal.querySelector(".ed-menu"),
      fine: modal.querySelector(".ed-fine-range"),
      fineVal: modal.querySelector(".ed-fine-value"),
      name: modal.querySelector(".ed-name"),
      sub: modal.querySelector(".ed-sub"),
      saveBtn: modal.querySelector("[data-ed=save]"),
      undoBtn: modal.querySelector("[data-ed=undo]"),
      redoBtn: modal.querySelector("[data-ed=redo]"),
    };

    ui.stage.addEventListener("pointerdown", onStageDown);
    ui.stage.addEventListener("pointermove", onStageMove);
    ui.stage.addEventListener("pointerup", onStageUp);
    ui.stage.addEventListener("pointercancel", onStageUp);
    ui.stage.addEventListener("wheel", onWheel, { passive: false });
    // The stage changes size while the modal settles and when the window is
    // resized; without this the fit is computed against a stale box.
    if (typeof ResizeObserver === "function") {
      let last = "";
      new ResizeObserver(() => {
        const box = ui.stage.clientWidth + "x" + ui.stage.clientHeight;
        if (box === last) return;
        last = box;
        render();
      }).observe(ui.stage);
    }
    ui.stage.addEventListener("dblclick", () => {
      setZoom(1);
    });
    ui.fine.addEventListener("input", () => {
      if (!s) return;
      const val = parseFloat(ui.fine.value) || 0;
      if (!s.fineGestureSnap && val !== s.fine) s.fineGestureSnap = snapshot();
      setFine(val);
    });
    ui.fine.addEventListener("change", commitFineGesture);
    ui.fine.addEventListener("pointerup", commitFineGesture);
    ui.fine.addEventListener("blur", commitFineGesture);
    ui.back.addEventListener("mousedown", (ev) => {
      if (ev.target === back) close(false);
    });
    modal.addEventListener("click", (ev) => {
      if (!ev.target.closest(".ed-ratiowrap")) ui.menu.classList.add("hidden");
      const item = ev.target.closest("[data-ratio]");
      if (item) {
        setRatio(item.dataset.ratio);
        ui.menu.classList.add("hidden");
        return;
      }
      const b = ev.target.closest("[data-ed]");
      if (!b) return;
      const act = b.dataset.ed;
      if (act === "rotl") rotate(-1);
      else if (act === "rotr") rotate(1);
      else if (act === "fliph") flip("h");
      else if (act === "flipv") flip("v");
      else if (act === "undo") undo();
      else if (act === "redo") redo();
      else if (act === "reset") resetAll();
      else if (act === "zoom-in") setZoom(s.zoom * 1.25);
      else if (act === "zoom-out") setZoom(s.zoom / 1.25);
      else if (act === "zoom-reset") setZoom(1);
      else if (act === "ratio") ui.menu.classList.toggle("hidden");
      else if (act === "fine-reset") {
        commitFineGesture();
        if (s && s.fine !== 0) {
          pushHistory();
          ui.fine.value = "0";
          setFine(0);
        }
      } else if (act === "close" || act === "cancel") close(false);
      else if (act === "save") save();
    });
  }

  function setZoom(z) {
    if (!s) return;
    const g = geom();
    zoomAt(z, g.cw / 2, g.workH / 2);
  }

  function syncControls() {
    if (!ui) return;
    ui.fine.value = String(s.fine);
    const ratio = RATIOS.find((r) => r.id === s.ratio) || RATIOS[0];
    ui.ratioLabel.textContent = ratio.label;
    ui.menu.querySelectorAll("[data-ratio]").forEach((b) => {
      b.classList.toggle("is-on", b.dataset.ratio === s.ratio);
    });
    updateButtons();
  }

  function updateButtons() {
    if (!ui || !s) return;
    ui.undoBtn.disabled = !s.history.length;
    ui.redoBtn.disabled = !s.future.length;
  }

  function dirty() {
    if (!s) return false;
    const c = s.crop;
    const bb = bbox();
    const full = c.x <= 0 && c.y <= 0 && c.w >= bb.w - 1 && c.h >= bb.h - 1;
    return !(s.rot === 0 && Math.abs(s.fine) < 0.05 && !s.flipH && !s.flipV && full);
  }

  async function close(force) {
    if (!s || s.confirmingClose) return;
    if (!force && dirty()) {
      s.confirmingClose = true;
      let ok = false;
      try {
        ok = window.OutpostUI
          ? await window.OutpostUI.confirm({
              title: "Discard edits?",
              message: "The changes you made to this image will be thrown away.",
              confirmLabel: "Discard",
              danger: true,
            })
          : window.confirm("Discard your edits?");
      } finally {
        if (s) s.confirmingClose = false;
      }
      if (!ok || !s) return;
    }
    clearTimeout(s.estimateTimer);
    ui.back.classList.add("hidden");
    document.removeEventListener("keydown", onKey, true);
    if (s.bmp && s.bmp.close) s.bmp.close();
    const resolve = s.resolve;
    s = null;
    if (resolve) resolve(null);
  }

  async function save() {
    if (!s || s.saving) return;
    s.saving = true;
    ui.saveBtn.disabled = true;
    ui.saveBtn.textContent = "Encoding…";
    try {
      const key = stateKey();
      let url = s.estimateKey === key ? s.estimateUrl : null;
      if (!url) {
        const out = encodeUrl();
        url = out && out.url;
      }
      if (!url) throw new Error("Could not encode the image");
      const blob = await urlToBlob(url);
      if (!blob) throw new Error("Could not encode the image");
      const resolve = s.resolve;
      clearTimeout(s.estimateTimer);
      ui.back.classList.add("hidden");
      document.removeEventListener("keydown", onKey, true);
      if (s.bmp && s.bmp.close) s.bmp.close();
      s = null;
      if (resolve) resolve(blob);
    } catch (err) {
      s.saving = false;
      ui.saveBtn.disabled = false;
      ui.saveBtn.textContent = "Attach edited";
      const message = String(err && err.message ? err.message : err);
      if (window.OutpostUI) window.OutpostUI.toast(message, "err");
      else window.alert(message);
    }
  }

  async function open(opts) {
    if (!ui) build();
    if (s) close(true);
    const dataUrl = String(opts && opts.dataUrl || "");
    if (!dataUrl) return null;
    const bmp = await decode(dataUrl);
    const name = String((opts && opts.name) || "image.png");
    return new Promise((resolve) => {
      s = {
        bmp,
        name,
        natural: { w: bmp.width, h: bmp.height },
        rot: 0,
        fine: 0,
        flipH: false,
        flipV: false,
        ratio: "free",
        crop: null,
        zoom: 1,
        pan: { x: 0, y: 0 },
        history: [],
        future: [],
        outMaxEdge: Math.max(256, parseInt((opts && opts.maxEdge) || 4096, 10) || 4096),
        fmt: extFormat(name),
        viewScale: 1,
        origin: { x: 0, y: 0 },
        drag: null,
        fineGestureSnap: null,
        confirmingClose: false,
        saving: false,
        resolve,
      };
      const bb = bbox();
      s.crop = fullCrop(bb);
      ui.name.textContent = name;
      ui.size.textContent = "";
      ui.size.classList.remove("is-busy");
      // Save disables the button while it encodes; reopening the editor must
      // not inherit that state, or the second image can never be attached.
      ui.saveBtn.disabled = false;
      ui.saveBtn.textContent = "Attach edited";
      ui.back.classList.remove("hidden");
      syncControls();
      document.addEventListener("keydown", onKey, true);
      requestAnimationFrame(render);
    });
  }

  window.OutpostImageEditor = {
    open,
    /* exposed for the smoke check in tests/manual runs */
    _bbox: () => (s ? bbox() : null),
    _state: () => (s ? snapshot() : null),
    _geom: { bboxOf, rotRect, flipRect, clampCrop },
  };
})();
