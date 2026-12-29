// The scale is a horseshoe in a 342 x 250 box: centre (171, 160), radius 143.
// Position 0 is at the bottom left and 100 at the bottom right.

const angleAt = (position: number) => ((210 - 2.4 * position) * Math.PI) / 180;

export function pointAt(position: number) {
  const a = angleAt(position);
  return {
    x: Number((171 + 143 * Math.cos(a)).toFixed(1)),
    y: Number((160 - 143 * Math.sin(a)).toFixed(1)),
  };
}

/** Degrees clockwise from the top of the horseshoe. */
export const turnAt = (position: number) => 2.4 * (position - 50);

/** The nearest position to a touch, given the box it landed in. */
export function positionOf(clientX: number, clientY: number, box: DOMRect) {
  const k = box.width / 342;
  const dx = (clientX - box.left) / k - 171;
  const dy = 160 - (clientY - box.top) / k;
  let a = (Math.atan2(dy, dx) * 180) / Math.PI;
  if (a < -90) a += 360;
  return Math.round(Math.max(0, Math.min(1, (210 - a) / 240)) * 100);
}
