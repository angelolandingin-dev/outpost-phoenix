/* Geometry check for frontend/dist/editor.js
 *
 * The editor preview and the exported file share one transform pipeline, so a
 * bug here shows up as a crop that drifts on rotate or an export that does not
 * match what the user framed. Run: node tests/editor_geom_check.js
 */
const path = require("path");

global.window = {};
require(path.join(__dirname, "..", "frontend", "dist", "editor.js"));

const {
  bboxOf,
  rotRect,
  flipRect,
  clampCrop,
  bboxToNorm,
  normToBBox,
  normalizeRect,
  cloneAnnotations,
  strokeWidthPx,
} = global.window.OutpostImageEditor._geom;

let failed = 0;
function eq(name, got, want) {
  const g = JSON.stringify(got);
  const w = JSON.stringify(want);
  if (g !== w) {
    failed++;
    console.log(`FAIL ${name}\n  got  ${g}\n  want ${w}`);
  } else {
    console.log(`ok   ${name}`);
  }
}

const img = { w: 100, h: 50 };

// Bounding box: 100x50 becomes 50x100 after a quarter turn, and returns.
eq("bbox 0deg", bboxOf(img, 0, 0), { w: 100, h: 50 });
eq("bbox 90deg", bboxOf(img, 90, 0), { w: 50, h: 100 });
eq("bbox 180deg", bboxOf(img, 180, 0), { w: 100, h: 50 });
eq("bbox 270deg", bboxOf(img, 270, 0), { w: 50, h: 100 });
eq("bbox 90deg + 15deg fine", bboxOf(img, 90, 15), { w: 74, h: 110 });

// A single pixel at (u,v) after a clockwise turn sits at (H-1-v, u), which is
// exactly what paint() does with ctx.rotate(+90deg).
eq("cw pixel lands where the canvas puts it", rotRect({ x: 7, y: 3, w: 1, h: 1 }, 1, img), {
  x: 46,
  y: 7,
  w: 1,
  h: 1,
});
eq("ccw pixel is the mirror of it", rotRect({ x: 46, y: 7, w: 1, h: 1 }, -1, { w: 50, h: 100 }), {
  x: 7,
  y: 3,
  w: 1,
  h: 1,
});

// Four quarter turns return the crop to where it started.
let rot = 0;
let crop = { x: 10, y: 5, w: 40, h: 20 };
for (let i = 0; i < 4; i++) {
  crop = rotRect(crop, 1, bboxOf(img, rot, 0));
  rot = (rot + 90) % 360;
}
eq("4x90 returns the crop to the origin", crop, { x: 10, y: 5, w: 40, h: 20 });

// Flipping twice is a no-op; flipping once mirrors across the bbox axis.
eq("flip h mirrors x", flipRect({ x: 10, y: 5, w: 40, h: 20 }, "h", img), { x: 50, y: 5, w: 40, h: 20 });
eq("flip v mirrors y", flipRect({ x: 10, y: 5, w: 40, h: 20 }, "v", img), { x: 10, y: 25, w: 40, h: 20 });
eq("flip h twice restores", flipRect(flipRect({ x: 10, y: 5, w: 40, h: 20 }, "h", img), "h", img), {
  x: 10,
  y: 5,
  w: 40,
  h: 20,
});

// Clamping keeps the crop inside the image and above the minimum size.
eq("clamp pulls a negative crop inside", clampCrop({ x: -30, y: -10, w: 50, h: 20 }, img, 1), { x: 0, y: 0, w: 50, h: 24 });
eq("clamp grows a sliver to the minimum", clampCrop({ x: 50, y: 20, w: 1, h: 1 }, img, 1), { x: 50, y: 20, w: 24, h: 24 });
eq("clamp shrinks an oversized crop", clampCrop({ x: 0, y: 0, w: 400, h: 400 }, img, 1), { x: 0, y: 0, w: 100, h: 50 });

function near(name, a, b, eps = 1e-6) {
  if (Math.abs(a.x - b.x) > eps || Math.abs(a.y - b.y) > eps) {
    failed++;
    console.log(`FAIL ${name}\n  got  ${JSON.stringify(a)}\n  want ${JSON.stringify(b)}`);
  } else {
    console.log(`ok   ${name}`);
  }
}

// Annotation normalized coordinates round-trip across rotate, straighten, and flip.
const cases = [
  { rot: 0, fine: 0, flipH: false, flipV: false },
  { rot: 90, fine: 0, flipH: false, flipV: false },
  { rot: 180, fine: 0, flipH: true, flipV: false },
  { rot: 270, fine: 0, flipH: false, flipV: true },
  { rot: 90, fine: 12.5, flipH: true, flipV: true },
];
for (const c of cases) {
  const bb = bboxOf(img, c.rot, c.fine);
  const pt = { x: 0.2, y: 0.75 };
  const bx = normToBBox(pt.x, pt.y, img, c.rot, c.fine, c.flipH, c.flipV, bb);
  const back = bboxToNorm(bx.x, bx.y, img, c.rot, c.fine, c.flipH, c.flipV, bb);
  near(`norm<->bbox round-trip rot=${c.rot} fine=${c.fine} h=${c.flipH} v=${c.flipV}`, back, pt);
}

// Specific corner check: (0, 0) after +90deg lands at top-right (50, 0) of 50x100 bbox.
near("norm (0,0) at 90deg lands at (50,0)", normToBBox(0, 0, img, 90, 0, false, false), { x: 50, y: 0 });

// normalizeRect clamps to [0..1] and handles reversed drags.
eq("normalizeRect reversed + clamped", normalizeRect(1.2, 0.8, -0.3, 0.2), {
  x: 0,
  y: 0.2,
  w: 1,
  h: 0.6000000000000001,
});

// cloneAnnotations deep-copies pen points for undo/redo isolation.
const origAnnos = [
  { kind: "pen", color: "#ef4444", size: "m", points: [{ x: 0.1, y: 0.2 }, { x: 0.3, y: 0.4 }] },
  { kind: "redact", x: 0.2, y: 0.2, w: 0.4, h: 0.1 },
];
const clonedAnnos = cloneAnnotations(origAnnos);
origAnnos[0].points[0].x = 0.99;
origAnnos[1].w = 0.99;
eq("cloneAnnotations isolates pen points", clonedAnnos[0].points[0].x, 0.1);
eq("cloneAnnotations isolates shape fields", clonedAnnos[1].w, 0.4);

// strokeWidthPx respects S < M < L and minimum widths.
const sW = strokeWidthPx("s", { w: 1000, h: 800 });
const mW = strokeWidthPx("m", { w: 1000, h: 800 });
const lW = strokeWidthPx("l", { w: 1000, h: 800 });
eq("strokeWidthPx ordering S < M < L", sW < mW && mW < lW, true);
eq("strokeWidthPx enforces minPx on tiny images", strokeWidthPx("s", { w: 100, h: 100 }), 2);

if (failed) {
  console.log(`\n${failed} check(s) failed`);
  process.exit(1);
}
console.log("\nall geometry checks passed");
