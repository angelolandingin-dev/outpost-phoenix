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
  const ANNO_TOOLS = [
    { id: "crop", label: "Crop", icon: '<path d="M6 2v14a2 2 0 0 0 2 2h14"/><path d="M18 22V8a2 2 0 0 0-2-2H2"/>' },
    { id: "pen", label: "Pen", icon: '<path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4Z"/>' },
    { id: "arrow", label: "Arrow", icon: '<path d="M5 19 19 5"/><path d="M9 5h10v10"/>' },
    { id: "rect", label: "Rect", icon: '<rect x="4" y="5" width="16" height="14" rx="1.5"/>' },
    { id: "redact", label: "Redact", icon: '<rect x="3" y="3" width="18" height="18" rx="2"/><path d="M9 3v18M15 3v18M3 9h18M3 15h18"/>' },
  ];
  const ANNO_COLORS = ["#ef4444", "#f59e0b", "#22c55e", "#3b82f6", "#ffffff"];
  const ANNO_SIZES = [
    { id: "s", label: "S", ratio: 0.003, minPx: 2 },
    { id: "m", label: "M", ratio: 0.006, minPx: 4 },
    { id: "l", label: "L", ratio: 0.011, minPx: 7 },
  ];

  let ui = null;
  let s = null;
  let mosaicCanvas = null;
  let mosaicCtx = null;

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

  function clamp01(v) {
    return Math.min(1, Math.max(0, v));
  }

  /* Maps a point in rotated/flipped bbox pixel space to normalized natural
   * image coordinates (0..1), the exact inverse of paint(). */
  function bboxToNorm(bx, by, natural, rot, fine, flipH, flipV, bb) {
    const b = bb || bboxOf(natural, rot, fine);
    const rad = ((rot + fine) * Math.PI) / 180;
    const cos = Math.cos(rad);
    const sin = Math.sin(rad);
    const rx = bx - b.w / 2;
    const ry = by - b.h / 2;
    const fx = rx * cos + ry * sin;
    const fy = -rx * sin + ry * cos;
    const lx = (flipH ? -1 : 1) * fx;
    const ly = (flipV ? -1 : 1) * fy;
    return {
      x: lx / natural.w + 0.5,
      y: ly / natural.h + 0.5,
    };
  }

  function normToBBox(u, v, natural, rot, fine, flipH, flipV, bb) {
    const b = bb || bboxOf(natural, rot, fine);
    const rad = ((rot + fine) * Math.PI) / 180;
    const cos = Math.cos(rad);
    const sin = Math.sin(rad);
    const lx = (u - 0.5) * natural.w;
    const ly = (v - 0.5) * natural.h;
    const fx = (flipH ? -1 : 1) * lx;
    const fy = (flipV ? -1 : 1) * ly;
    return {
      x: b.w / 2 + fx * cos - fy * sin,
      y: b.h / 2 + fx * sin + fy * cos,
    };
  }

  function normalizeRect(x1, y1, x2, y2) {
    const a = clamp01(x1);
    const b = clamp01(y1);
    const c = clamp01(x2);
    const d = clamp01(y2);
    return {
      x: Math.min(a, c),
      y: Math.min(b, d),
      w: Math.abs(c - a),
      h: Math.abs(d - b),
    };
  }

  function cloneAnnotations(list) {
    if (!Array.isArray(list)) return [];
    return list.map((a) =>
      a.kind === "pen"
        ? { ...a, points: a.points.map((pt) => ({ x: pt.x, y: pt.y })) }
        : { ...a }
    );
  }

  function strokeWidthPx(sizeId, natural) {
    const spec = ANNO_SIZES.find((item) => item.id === sizeId) || ANNO_SIZES[1];
    return Math.max(spec.minPx, Math.max(natural.w, natural.h) * spec.ratio);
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
      annotations: cloneAnnotations(s.annotations),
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
    s.annotations = cloneAnnotations(snap.annotations || []);
    s.draft = null;
    s.annoVersion += 1;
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
    s.annotations = [];
    s.draft = null;
    s.annoVersion += 1;
    s.crop = fullCrop(bbox());
    syncControls();
    render();
  }

  function clearMarks() {
    if (!s || !s.annotations.length) return;
    pushHistory();
    s.annotations = [];
    s.draft = null;
    s.annoVersion += 1;
    syncControls();
    render();
  }

  function setTool(tool) {
    if (!s) return;
    s.tool = tool;
    s.draft = null;
    syncControls();
    render();
  }

  // ---- drawing -----------------------------------------------------------
  function drawRedact(ctx, a, nw, nh, isDraft) {
    const rx = Math.max(0, Math.min(nw, a.x * nw));
    const ry = Math.max(0, Math.min(nh, a.y * nh));
    const rw = Math.max(0, Math.min(nw - rx, a.w * nw));
    const rh = Math.max(0, Math.min(nh - ry, a.h * nh));
    if (rw >= 1 && rh >= 1 && s && s.bmp) {
      const block = Math.max(6, Math.min(28, Math.round(Math.min(nw, nh) / 48)));
      const cols = Math.max(1, Math.round(rw / block));
      const rows = Math.max(1, Math.round(rh / block));
      if (!mosaicCanvas) {
        mosaicCanvas = document.createElement("canvas");
        mosaicCtx = mosaicCanvas.getContext("2d");
      }
      if (mosaicCanvas.width !== cols) mosaicCanvas.width = cols;
      if (mosaicCanvas.height !== rows) mosaicCanvas.height = rows;
      mosaicCtx.imageSmoothingEnabled = true;
      mosaicCtx.imageSmoothingQuality = "medium";
      mosaicCtx.clearRect(0, 0, cols, rows);
      mosaicCtx.drawImage(s.bmp, rx, ry, rw, rh, 0, 0, cols, rows);
      ctx.save();
      ctx.imageSmoothingEnabled = false;
      ctx.drawImage(mosaicCanvas, 0, 0, cols, rows, -nw / 2 + rx, -nh / 2 + ry, rw, rh);
      ctx.restore();
    }
    if (isDraft && rw >= 1 && rh >= 1) {
      const lw = Math.max(1, 1.5 / (s.viewScale || 1));
      ctx.save();
      ctx.strokeStyle = "rgba(255, 255, 255, 0.9)";
      ctx.lineWidth = lw;
      ctx.setLineDash([lw * 4, lw * 3]);
      ctx.strokeRect(-nw / 2 + rx, -nh / 2 + ry, rw, rh);
      ctx.restore();
    }
  }

  function drawAnnotation(ctx, a, natural, isDraft) {
    const nw = natural.w;
    const nh = natural.h;
    if (a.kind === "redact") {
      drawRedact(ctx, a, nw, nh, isDraft);
      return;
    }
    const lw = strokeWidthPx(a.size, natural);
    ctx.save();
    ctx.strokeStyle = a.color;
    ctx.fillStyle = a.color;
    ctx.lineWidth = lw;
    ctx.lineCap = "round";
    ctx.lineJoin = "round";

    if (a.kind === "pen") {
      const pts = a.points || [];
      if (!pts.length) {
        ctx.restore();
        return;
      }
      if (pts.length === 1) {
        ctx.beginPath();
        ctx.arc((pts[0].x - 0.5) * nw, (pts[0].y - 0.5) * nh, lw / 2, 0, Math.PI * 2);
        ctx.fill();
      } else {
        ctx.beginPath();
        ctx.moveTo((pts[0].x - 0.5) * nw, (pts[0].y - 0.5) * nh);
        for (let i = 1; i < pts.length - 1; i += 1) {
          const xi = (pts[i].x - 0.5) * nw;
          const yi = (pts[i].y - 0.5) * nh;
          const xn = (pts[i + 1].x - 0.5) * nw;
          const yn = (pts[i + 1].y - 0.5) * nh;
          ctx.quadraticCurveTo(xi, yi, (xi + xn) / 2, (yi + yn) / 2);
        }
        const last = pts[pts.length - 1];
        ctx.lineTo((last.x - 0.5) * nw, (last.y - 0.5) * nh);
        ctx.stroke();
      }
    } else if (a.kind === "arrow") {
      const ax = (a.x1 - 0.5) * nw;
      const ay = (a.y1 - 0.5) * nh;
      const bx = (a.x2 - 0.5) * nw;
      const by = (a.y2 - 0.5) * nh;
      const len = Math.hypot(bx - ax, by - ay);
      if (len >= 1) {
        const ang = Math.atan2(by - ay, bx - ax);
        const headLen = Math.min(len * 0.55, Math.max(lw * 3.4, 10));
        const spread = Math.PI / 6.5;
        const shaftEnd = Math.max(0, len - headLen * 0.72);
        ctx.beginPath();
        ctx.moveTo(ax, ay);
        ctx.lineTo(ax + Math.cos(ang) * shaftEnd, ay + Math.sin(ang) * shaftEnd);
        ctx.stroke();

        ctx.beginPath();
        ctx.moveTo(bx, by);
        ctx.lineTo(bx - headLen * Math.cos(ang - spread), by - headLen * Math.sin(ang - spread));
        ctx.lineTo(bx - headLen * Math.cos(ang + spread), by - headLen * Math.sin(ang + spread));
        ctx.closePath();
        ctx.fill();
      }
    } else if (a.kind === "rect") {
      const rx = -nw / 2 + a.x * nw;
      const ry = -nh / 2 + a.y * nh;
      const rw = a.w * nw;
      const rh = a.h * nh;
      if (rw >= 0.5 && rh >= 0.5) {
        ctx.strokeRect(rx, ry, rw, rh);
      }
    }
    ctx.restore();
  }

  function paint(ctx, bb, scale, dx, dy, includeDraft) {
    ctx.save();
    ctx.translate(dx + (bb.w / 2) * scale, dy + (bb.h / 2) * scale);
    ctx.scale(scale, scale);
    ctx.rotate(((s.rot + s.fine) * Math.PI) / 180);
    ctx.scale(s.flipH ? -1 : 1, s.flipV ? -1 : 1);
    ctx.drawImage(s.bmp, -s.natural.w / 2, -s.natural.h / 2, s.natural.w, s.natural.h);
    const hasList = s.annotations && s.annotations.length > 0;
    const hasDraft = Boolean(includeDraft && s.draft);
    if (hasList || hasDraft) {
      ctx.save();
      ctx.beginPath();
      ctx.rect(-s.natural.w / 2, -s.natural.h / 2, s.natural.w, s.natural.h);
      ctx.clip();
      if (hasList) {
        for (let i = 0; i < s.annotations.length; i += 1) {
          drawAnnotation(ctx, s.annotations[i], s.natural, false);
        }
      }
      if (hasDraft) {
        drawAnnotation(ctx, s.draft, s.natural, true);
      }
      ctx.restore();
    }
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
    const dockH = ui.dock ? ui.dock.offsetHeight : 0;
    const workH = Math.max(120, ch - Math.max(74, dockH + 26));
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
    paint(ctx, bb, s.viewScale, originX, originY, true);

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
    return [
      s.rot,
      s.fine,
      s.flipH ? 1 : 0,
      s.flipV ? 1 : 0,
      c.x,
      c.y,
      c.w,
      c.h,
      s.outMaxEdge,
      s.fmt.type,
      s.annoVersion,
      s.annotations.length,
    ].join("|");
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
    paint(ctx, bb, out.scale, -crop.x * out.scale, -crop.y * out.scale, false);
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

  function toNormClamped(px, py) {
    const b = toBBox(px, py);
    const pt = bboxToNorm(b.x, b.y, s.natural, s.rot, s.fine, s.flipH, s.flipV, s.bb || bbox());
    return { x: clamp01(pt.x), y: clamp01(pt.y) };
  }

  function onStageDown(ev) {
    if (ev.button !== 0) return;
    if (ev.target.closest && ev.target.closest(".ed-hud, .ed-x, .ed-dock")) return;
    const p = stagePoint(ev);
    try {
      ui.stage.setPointerCapture(ev.pointerId);
    } catch (_) {}

    if (s.tool !== "crop") {
      const pt = toNormClamped(p.x, p.y);
      const beforeSnap = snapshot();
      if (s.tool === "pen") {
        s.draft = { kind: "pen", color: s.color, size: s.strokeSize, points: [pt] };
      } else if (s.tool === "arrow") {
        s.draft = { kind: "arrow", color: s.color, size: s.strokeSize, x1: pt.x, y1: pt.y, x2: pt.x, y2: pt.y };
      } else if (s.tool === "rect") {
        s.draft = { kind: "rect", color: s.color, size: s.strokeSize, x: pt.x, y: pt.y, w: 0, h: 0 };
      } else if (s.tool === "redact") {
        s.draft = { kind: "redact", x: pt.x, y: pt.y, w: 0, h: 0 };
      }
      s.drag = {
        mode: "annotate",
        tool: s.tool,
        startX: p.x,
        startY: p.y,
        lastX: p.x,
        lastY: p.y,
        startNorm: pt,
        beforeSnap,
        pointerId: ev.pointerId,
      };
      ev.preventDefault();
      render();
      return;
    }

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
    if (d.mode === "annotate") {
      if (!s.draft) return;
      const pt = toNormClamped(p.x, p.y);
      if (d.tool === "pen") {
        if (Math.hypot(p.x - d.lastX, p.y - d.lastY) >= 1.5) {
          s.draft.points.push(pt);
          d.lastX = p.x;
          d.lastY = p.y;
          render();
        }
      } else if (d.tool === "arrow") {
        s.draft.x2 = pt.x;
        s.draft.y2 = pt.y;
        render();
      } else if (d.tool === "rect" || d.tool === "redact") {
        const r = normalizeRect(d.startNorm.x, d.startNorm.y, pt.x, pt.y);
        s.draft.x = r.x;
        s.draft.y = r.y;
        s.draft.w = r.w;
        s.draft.h = r.h;
        render();
      }
      return;
    }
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

  function onStageUp(ev) {
    if (!s || !s.drag) return;
    const d = s.drag;
    const id = d.pointerId;
    s.drag = null;
    try {
      ui.stage.releasePointerCapture(id);
    } catch (_) {}
    if (d.mode === "annotate") {
      const draft = s.draft;
      s.draft = null;
      if (draft && (!ev || ev.type !== "pointercancel")) {
        let valid = false;
        if (draft.kind === "pen") {
          valid = draft.points && draft.points.length >= 1;
        } else if (draft.kind === "arrow") {
          const dx = (draft.x2 - draft.x1) * s.natural.w;
          const dy = (draft.y2 - draft.y1) * s.natural.h;
          valid = Math.hypot(dx, dy) >= 4;
        } else if (draft.kind === "rect" || draft.kind === "redact") {
          valid = draft.w * s.natural.w >= 4 && draft.h * s.natural.h >= 4;
        }
        if (valid) {
          pushHistory(d.beforeSnap);
          s.annotations.push(draft);
          s.annoVersion += 1;
          syncControls();
        }
      }
      render();
    }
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
      if (s.drag && s.drag.mode === "annotate") {
        const id = s.drag.pointerId;
        s.drag = null;
        s.draft = null;
        try {
          ui.stage.releasePointerCapture(id);
        } catch (_) {}
        render();
        return;
      }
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

  function ensureAnnoStyles() {
    if (document.getElementById("ed-anno-styles")) return;
    const style = document.createElement("style");
    style.id = "ed-anno-styles";
    style.textContent = `
      .ed-dock {
        flex-direction: column;
        gap: 6px;
      }
      .ed-dock-main {
        display: flex;
        align-items: center;
        flex-wrap: wrap;
        justify-content: center;
        gap: 4px;
        row-gap: 5px;
      }
      .ed-anno-row {
        display: flex;
        align-items: center;
        flex-wrap: wrap;
        justify-content: center;
        gap: 6px;
        padding: 4px 7px;
        border-radius: 10px;
        background: var(--bg-elevated, #1f232e);
        border: 1px solid var(--border, rgba(255, 255, 255, 0.09));
        color: var(--text-1, var(--text, #eef1f7));
      }
      .ed-anno-modes,
      .ed-anno-style,
      .ed-anno-swatches,
      .ed-anno-sizes {
        display: inline-flex;
        align-items: center;
        gap: 3px;
      }
      .ed-anno-style {
        gap: 7px;
        padding-left: 7px;
        border-left: 1px solid var(--border, rgba(255, 255, 255, 0.1));
      }
      .ed-anno-pill {
        height: 26px;
        padding: 0 9px;
        display: inline-flex;
        align-items: center;
        gap: 5px;
        border: 1px solid transparent;
        border-radius: 7px;
        background: transparent;
        color: var(--text-2, var(--text, #9ba3b5));
        font-size: 11.5px;
        font-weight: 550;
        cursor: pointer;
        transition: background 0.12s ease, color 0.12s ease, border-color 0.12s ease;
      }
      .ed-anno-pill svg {
        width: 13px;
        height: 13px;
        flex-shrink: 0;
      }
      .ed-anno-pill:hover {
        background: var(--bg-hover, rgba(255, 255, 255, 0.06));
        color: var(--text-1, var(--text, #eef1f7));
      }
      .ed-anno-pill.is-on {
        background: var(--accent, #e06738);
        border-color: var(--accent, #e06738);
        color: #ffffff;
      }
      .ed-anno-swatch {
        width: 18px;
        height: 18px;
        padding: 0;
        border-radius: 999px;
        border: 1px solid var(--border-strong, rgba(128, 128, 128, 0.38));
        cursor: pointer;
        transition: transform 0.12s ease, box-shadow 0.12s ease;
      }
      .ed-anno-swatch:hover {
        transform: scale(1.1);
      }
      .ed-anno-swatch.is-on {
        transform: scale(1.12);
        box-shadow: 0 0 0 2px var(--bg-elevated, #1f232e), 0 0 0 3.5px var(--accent, #e06738);
      }
      .ed-anno-size {
        min-width: 24px;
        height: 24px;
        padding: 0 6px;
        border: 1px solid var(--border, rgba(255, 255, 255, 0.1));
        border-radius: 6px;
        background: transparent;
        color: var(--text-2, var(--text, #9ba3b5));
        font-size: 11px;
        font-weight: 600;
        cursor: pointer;
      }
      .ed-anno-size:hover {
        background: var(--bg-hover, rgba(255, 255, 255, 0.06));
        color: var(--text-1, var(--text, #eef1f7));
      }
      .ed-anno-size.is-on {
        background: var(--accent-soft, rgba(224, 103, 56, 0.16));
        border-color: var(--accent-border, var(--accent, #e06738));
        color: var(--text-1, var(--text, #eef1f7));
      }
      .ed-anno-clear {
        height: 26px;
        padding: 0 9px;
        margin-left: 2px;
        border: 1px solid var(--border, rgba(255, 255, 255, 0.12));
        border-radius: 7px;
        background: transparent;
        color: var(--text-2, var(--text, #9ba3b5));
        font-size: 11.5px;
        font-weight: 550;
        cursor: pointer;
      }
      .ed-anno-clear:hover {
        background: rgba(239, 68, 68, 0.14);
        border-color: rgba(239, 68, 68, 0.42);
        color: var(--text-1, var(--text, #eef1f7));
      }
      .ed-stage.is-annotating {
        cursor: crosshair;
      }
      .ed-crop--passive {
        pointer-events: none;
      }
      .ed-crop--passive .ed-handle {
        opacity: 0.2;
      }
    `;
    document.head.appendChild(style);
  }

  function build() {
    ensureAnnoStyles();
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
        <div class="ed-anno-row">
          <div class="ed-anno-modes" role="group" aria-label="Annotation mode">
            ${ANNO_TOOLS.map(
              (t) => `<button type="button" class="ed-anno-pill" data-anno-tool="${t.id}" title="${t.label}">${icon(t.icon)}<span>${t.label}</span></button>`
            ).join("")}
          </div>
          <div class="ed-anno-style hidden">
            <div class="ed-anno-swatches" role="group" aria-label="Stroke color">
              ${ANNO_COLORS.map(
                (c) => `<button type="button" class="ed-anno-swatch" data-anno-color="${c}" title="${c}" style="background:${c}"></button>`
              ).join("")}
            </div>
            <div class="ed-anno-sizes" role="group" aria-label="Stroke size">
              ${ANNO_SIZES.map(
                (sz) => `<button type="button" class="ed-anno-size" data-anno-size="${sz.id}" title="Stroke ${sz.label}">${sz.label}</button>`
              ).join("")}
            </div>
          </div>
          <button type="button" class="ed-anno-clear hidden" data-ed="clear-marks" title="Remove all annotations">Clear marks</button>
        </div>
        <div class="ed-dock-main">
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
            <button type="button" class="ed-chip ed-reset-chip" data-ed="reset" title="Reset rotation, flips, crop, marks and zoom">Reset</button>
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
        </div>
      </div>`;
    back.appendChild(modal);
    document.querySelectorAll(".ed-backdrop").forEach((old) => old.remove());
    document.body.appendChild(back);

    ui = {
      back,
      modal,
      dock: modal.querySelector(".ed-dock"),
      annoRow: modal.querySelector(".ed-anno-row"),
      annoStyle: modal.querySelector(".ed-anno-style"),
      clearMarksBtn: modal.querySelector("[data-ed=clear-marks]"),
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
      if (s && s.tool === "crop") setZoom(1);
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
      const toolBtn = ev.target.closest("[data-anno-tool]");
      if (toolBtn) {
        setTool(toolBtn.dataset.annoTool);
        return;
      }
      const colorBtn = ev.target.closest("[data-anno-color]");
      if (colorBtn && s) {
        s.color = colorBtn.dataset.annoColor;
        syncControls();
        return;
      }
      const sizeBtn = ev.target.closest("[data-anno-size]");
      if (sizeBtn && s) {
        s.strokeSize = sizeBtn.dataset.annoSize;
        syncControls();
        return;
      }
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
      else if (act === "clear-marks") clearMarks();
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
    if (!ui || !s) return;
    ui.fine.value = String(s.fine);
    const ratio = RATIOS.find((r) => r.id === s.ratio) || RATIOS[0];
    ui.ratioLabel.textContent = ratio.label;
    ui.menu.querySelectorAll("[data-ratio]").forEach((b) => {
      b.classList.toggle("is-on", b.dataset.ratio === s.ratio);
    });
    const showStyle = s.tool === "pen" || s.tool === "arrow" || s.tool === "rect";
    ui.annoStyle.classList.toggle("hidden", !showStyle);
    ui.annoRow.querySelectorAll("[data-anno-tool]").forEach((b) => {
      b.classList.toggle("is-on", b.dataset.annoTool === s.tool);
    });
    ui.annoRow.querySelectorAll("[data-anno-color]").forEach((b) => {
      b.classList.toggle("is-on", b.dataset.annoColor === s.color);
    });
    ui.annoRow.querySelectorAll("[data-anno-size]").forEach((b) => {
      b.classList.toggle("is-on", b.dataset.annoSize === s.strokeSize);
    });
    ui.clearMarksBtn.classList.toggle("hidden", !s.annotations.length);
    const annotating = s.tool !== "crop";
    ui.stage.classList.toggle("is-annotating", annotating);
    ui.crop.classList.toggle("ed-crop--passive", annotating);
    updateButtons();
  }

  function updateButtons() {
    if (!ui || !s) return;
    ui.undoBtn.disabled = !s.history.length;
    ui.redoBtn.disabled = !s.future.length;
    if (ui.clearMarksBtn) ui.clearMarksBtn.classList.toggle("hidden", !s.annotations.length);
  }

  function dirty() {
    if (!s) return false;
    const c = s.crop;
    const bb = bbox();
    const full = c.x <= 0 && c.y <= 0 && c.w >= bb.w - 1 && c.h >= bb.h - 1;
    return !(s.rot === 0 && Math.abs(s.fine) < 0.05 && !s.flipH && !s.flipV && full && s.annotations.length === 0);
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
        tool: "crop",
        color: ANNO_COLORS[0],
        strokeSize: "m",
        annotations: [],
        draft: null,
        annoVersion: 0,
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
    _geom: { bboxOf, rotRect, flipRect, clampCrop, bboxToNorm, normToBBox, normalizeRect, cloneAnnotations, strokeWidthPx },
  };
})();
