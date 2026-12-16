import type { CSSProperties } from "react";

const GLYPHS: { glyph: string; x: number; y: number; size: number; turn: number; phone?: boolean }[] = [
  { glyph: "Aa", x: 7, y: 110, size: 66, turn: -8 },
  { glyph: "∑", x: 17, y: 206, size: 76, turn: 6, phone: true },
  { glyph: "π", x: 26, y: 92, size: 54, turn: -4 },
  { glyph: "{ }", x: 73, y: 96, size: 56, turn: 5 },
  { glyph: "√", x: 83, y: 196, size: 76, turn: -6, phone: true },
  { glyph: "Ї", x: 92, y: 100, size: 60, turn: 8 },
  { glyph: "?", x: 4, y: 262, size: 52, turn: 10, phone: true },
  { glyph: "λ", x: 94, y: 266, size: 54, turn: -10, phone: true },
  { glyph: "≈", x: 31, y: 282, size: 50, turn: 0 },
  { glyph: "∞", x: 67, y: 290, size: 52, turn: 0 },
];

export function Atmosphere({ className }: { className?: string }) {
  return (
    <div className={className ? `atmo ${className}` : "atmo"} aria-hidden>
      {GLYPHS.map((g) => (
        <span
          key={g.glyph}
          className={g.phone ? "atmo-glyph phone" : "atmo-glyph"}
          style={{ "--x": `${g.x}%`, "--y": `${g.y}px`, "--size": `${g.size}px`, "--turn": `${g.turn}deg` } as CSSProperties}
        >
          {g.glyph}
        </span>
      ))}
    </div>
  );
}
