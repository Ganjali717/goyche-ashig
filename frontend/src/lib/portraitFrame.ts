export interface Point { x: number; y: number }
export interface Box { x: number; y: number; w: number; h: number }
export interface FoundFace { x: number; y: number; size: number }

const FACE_SHARE = 0.3;
const EYE_LINE = 0.45;
const RESTING_Y = 35;
const CLOSEST = 240;

/** The 4:5 part of a w×h picture that becomes the portrait: what the media
 * worker will cut (backend/internal/portrait/frame.go), shown before saving.
 * portraitFrame.cases.json is the test of both. */
export function portraitFrame(w: number, h: number, focus?: Point | null, crop?: Box | null, face?: FoundFace | null): Box {
  const most = Math.min(w, (h * 4) / 5);
  const least = Math.min(most, CLOSEST);
  const known = face && !(focus && Math.hypot(((focus.x - face.x) * w) / 100, ((focus.y - face.y) * h) / 100) > (face.size * h) / 100) ? face : null;
  let width = most;
  let line = EYE_LINE;
  let at: Point = { x: 50, y: RESTING_Y };
  if (crop) {
    width = Math.max((crop.w * w) / 100, (((crop.h * h) / 100) * 4) / 5);
    line = 0.5;
    at = { x: crop.x + crop.w / 2, y: crop.y + crop.h / 2 };
  } else if (known) {
    width = ((((known.size * h) / 100) / FACE_SHARE) * 4) / 5;
    at = known;
  }
  if (focus) at = focus;
  width = Math.min(most, Math.max(least, width));
  const height = (width * 5) / 4;
  const x = Math.max(0, Math.min(w - width, (at.x * w) / 100 - width / 2));
  const y = Math.max(0, Math.min(h - height, (at.y * h) / 100 - height * line));
  const out = { x: Math.round(x), y: Math.round(y), w: Math.min(Math.round(width), w), h: Math.min(Math.round(height), h) };
  return { ...out, x: Math.min(out.x, w - out.w), y: Math.min(out.y, h - out.h) };
}
