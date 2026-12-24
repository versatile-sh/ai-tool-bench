// The look of the bench: the ground, the letters and the person with the needle of its own site.
const ink = (svg, t, extra = {}) =>
  Object.entries({ person: t.ink, needle: t.accent, quiet: t.quiet, ground: t.bg, ...extra }).reduce((s, [name, color]) => s.replaceAll(`{${name}}`, color), svg);
const inner = (svg) => svg.replace(/^<svg[^>]*>/, "").replace(/<\/svg>\s*$/, "");

const point = (cx, cy, radius, degrees) => [cx - radius * Math.cos((degrees * Math.PI) / 180), cy - radius * Math.sin((degrees * Math.PI) / 180)];

export default {
  why: "The site of the bench: black or white ground, letters of Space Grotesk, and one orange needle that a person pushes.",
  faces: {
    title: ["space-grotesk", "space-grotesk-latin-700-normal.woff"],
    strong: ["noto-sans", "noto-sans-latin-600-normal.woff"],
    words: ["noto-sans", "noto-sans-latin-400-normal.woff"],
    code: ["jetbrains-mono", "jetbrains-mono-latin-500-normal.woff"],
  },
  tokens: {
    dark: { bg: "#010101", ink: "#fafafb", muted: "#9b9ca4", accent: "#ff7a2f", accentText: "#ff7a2f", quiet: "#4a4b52", box: "#0f0f11", line: "#fafafb", grid: 0, glow: 0 },
    light: { bg: "#ffffff", ink: "#111113", muted: "#5b5c64", accent: "#f2600c", accentText: "#b84300", quiet: "#c6c6cd", box: "#f7f7f8", line: "#111113", grid: 0, glow: 0 },
  },
  hero(kit, t, phone) {
    kit.reset();
    const { F, centered, text, width, wrap, r, spec, frame } = kit;
    const g = phone
      ? { w: 640, h: 560, cy: 236, ring: 186, scale: 2.7, small: 22, name: [348, 80], pitch: [414, 36], sub: [466, 25] }
      : { w: 1200, h: 560, cy: 268, ring: 234, scale: 3.5, small: 22, name: [392, 104], pitch: [456, 40], sub: [504, 26] };
    const cx = g.w / 2;
    const needle = 112;
    const ring = [];
    for (let d = 0; d <= 180; d += 3) {
      const long = d % 15 === 0;
      const won = d > 91 && d < needle;
      const [x1, y1] = point(cx, g.cy, g.ring - (long ? 20 : 12), d);
      const [x2, y2] = point(cx, g.cy, g.ring, d);
      ring.push(`<path d="M${r(x1)} ${r(y1)}L${r(x2)} ${r(y2)}" stroke="${won ? t.good : t.quiet}" stroke-width="${long ? 5 : 3}" stroke-linecap="round"/>`);
    }
    const dial = inner(ink(kit.read("art/dial.svg"), t)).replace(/<g fill="none" stroke-width="3.4" stroke-linecap="round">.*?<\/g>/, "");
    const [more, less] = ["costs more", "costs less"];
    const ends = phone
      ? centered(F.words, more, cx - g.ring + 10, g.cy + 32, g.small, t.muted) + centered(F.words, less, cx + g.ring - 10, g.cy + 32, g.small, t.muted)
      : text(F.words, more, cx - g.ring - 18 - width(F.words, more, g.small), g.cy + 8, g.small, t.muted) + text(F.words, less, cx + g.ring + 18, g.cy + 8, g.small, t.muted);
    const body = [
      ring.join(""),
      `<g transform="translate(${r(cx - 70 * g.scale)} ${r(g.cy - 66 * g.scale)}) scale(${g.scale})">${dial}</g>`,
      ends,
      centered(F.title, spec.name, cx, g.name[0], g.name[1], t.ink),
      centered(F.title, spec.pitch.join(""), cx, g.pitch[0], g.pitch[1], t.ink),
      ...wrap(F.words, spec.sub, g.sub[1], g.w - 80, "hero sub").map((line, i) => centered(F.words, line, cx, g.sub[0] + i * g.sub[1] * 1.36, g.sub[1], t.muted)),
    ].join("");
    return frame(t, g.w, g.h, spec.heroLabel, body);
  },
  section(kit, t, { title, at, of }) {
    kit.reset();
    const { F, centered, r, frame } = kit;
    const w = 760;
    const h = 126;
    const ground = 112;
    const step = 16;
    const x = w * ((at + 0.5) / of);
    const ticks = [];
    for (let i = 0; i * step <= w - 8; i++) {
      const at = 4 + i * step;
      const long = i % 5 === 0;
      ticks.push(`<path d="M${at} ${ground + 2}V${ground + (long ? 12 : 8)}" stroke="${at < x ? t.ink : t.quiet}" stroke-opacity="${at < x ? 0.75 : 1}" stroke-width="2" stroke-linecap="round"/>`);
    }
    const scale = 0.86;
    const push = inner(ink(kit.read("art/push.svg"), t, { ground: "none" }));
    const body = [
      ticks.join(""),
      `<g transform="translate(${r(x - 70 * scale)} ${r(ground - 65.5 * scale)}) scale(${scale})">${push}</g>`,
      centered(F.title, title, w / 2, 44, 42, t.ink),
    ].join("");
    return frame(t, w, h, title, body, undefined, null, true);
  },
};
