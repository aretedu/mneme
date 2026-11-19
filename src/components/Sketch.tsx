import { useEffect, useRef, useState, type PointerEvent as ReactPointerEvent } from "react";
import { pointCount, strokePath, type Drawing, type Stroke } from "../lib/poetry";
import { Icon } from "./Modal";

export const CANVAS_WIDTH = 480;
export const CANVAS_HEIGHT = 300;
const MAX_STROKES = 400;
const MAX_POINTS = 40000;
const COLORS = ["#1e2427", "#067a59", "#1f5fa8", "#a3302a", "#e08a1e", "#7a3fb0", "#d94f8c", "#8a5a00"];
const WIDTHS = [3, 6, 12, 24];
const PAPER = "#ffffff";

export function emptyDrawing(): Drawing {
  return { width: CANVAS_WIDTH, height: CANVAS_HEIGHT, background: PAPER, strokes: [] };
}

export function DrawingView({ drawing, className, label }: { drawing: Drawing; className?: string; label?: string }) {
  return (
    <svg className={className ? `drawing ${className}` : "drawing"} viewBox={`0 0 ${drawing.width} ${drawing.height}`} role="img" aria-label={label ?? "малюнок"}>
      <rect width={drawing.width} height={drawing.height} fill={drawing.background} />
      {drawing.strokes.map((s, i) => (
        <path key={i} d={strokePath(s.points)} fill="none" stroke={s.erase ? drawing.background : s.color} strokeWidth={s.width} strokeLinecap="round" strokeLinejoin="round" />
      ))}
    </svg>
  );
}

export function SketchCanvas({ value, onChange }: { value: Drawing; onChange: (d: Drawing) => void }) {
  const canvas = useRef<HTMLCanvasElement | null>(null);
  const live = useRef<Stroke | null>(null);
  const [color, setColor] = useState(COLORS[0]!);
  const [width, setWidth] = useState(WIDTHS[1]!);
  const [erase, setErase] = useState(false);
  const [redo, setRedo] = useState<Stroke[]>([]);
  const full = value.strokes.length >= MAX_STROKES || pointCount(value) >= MAX_POINTS;

  const paint = (extra: Stroke | null) => {
    const el = canvas.current;
    const ctx = el?.getContext("2d");
    if (!el || !ctx) return;
    ctx.fillStyle = value.background;
    ctx.fillRect(0, 0, el.width, el.height);
    for (const s of extra ? [...value.strokes, extra] : value.strokes) {
      ctx.strokeStyle = s.erase ? value.background : s.color;
      ctx.lineWidth = s.width;
      ctx.lineCap = "round";
      ctx.lineJoin = "round";
      ctx.stroke(new Path2D(strokePath(s.points)));
    }
  };

  useEffect(() => paint(live.current));

  const point = (e: ReactPointerEvent<HTMLCanvasElement>): [number, number] => {
    const rect = e.currentTarget.getBoundingClientRect();
    const x = Math.round(((e.clientX - rect.left) / rect.width) * value.width);
    const y = Math.round(((e.clientY - rect.top) / rect.height) * value.height);
    return [Math.min(value.width, Math.max(0, x)), Math.min(value.height, Math.max(0, y))];
  };

  const down = (e: ReactPointerEvent<HTMLCanvasElement>) => {
    if (full || (e.pointerType === "mouse" && e.button !== 0)) return;
    e.currentTarget.setPointerCapture(e.pointerId);
    const [x, y] = point(e);
    live.current = { color, width: erase ? Math.max(width, 12) : width, erase: erase || undefined, points: [x, y] };
    paint(live.current);
  };

  const move = (e: ReactPointerEvent<HTMLCanvasElement>) => {
    const stroke = live.current;
    if (!stroke) return;
    const [x, y] = point(e);
    const n = stroke.points.length;
    if (Math.hypot(x - stroke.points[n - 2]!, y - stroke.points[n - 1]!) < 2) return;
    if (pointCount(value) + n / 2 >= MAX_POINTS) return;
    stroke.points.push(x, y);
    paint(stroke);
  };

  const up = () => {
    const stroke = live.current;
    live.current = null;
    if (!stroke) return;
    setRedo([]);
    onChange({ ...value, strokes: [...value.strokes, stroke] });
  };

  const undo = () => {
    const last = value.strokes[value.strokes.length - 1];
    if (!last) return;
    setRedo((r) => [...r, last]);
    onChange({ ...value, strokes: value.strokes.slice(0, -1) });
  };

  const again = () => {
    const last = redo[redo.length - 1];
    if (!last) return;
    setRedo((r) => r.slice(0, -1));
    onChange({ ...value, strokes: [...value.strokes, last] });
  };

  return (
    <div className="sketch">
      <canvas
        ref={canvas}
        className="sketch-canvas"
        width={value.width}
        height={value.height}
        onPointerDown={down}
        onPointerMove={move}
        onPointerUp={up}
        onPointerCancel={up}
        aria-label="полотно для малювання"
      />
      <div className="sketch-tools" role="toolbar" aria-label="інструменти">
        <div className="sketch-colors">
          {COLORS.map((c) => (
            <button
              key={c}
              type="button"
              className={!erase && color === c ? "swatch active" : "swatch"}
              style={{ background: c }}
              aria-label={`колір ${c}`}
              aria-pressed={!erase && color === c}
              onClick={() => {
                setColor(c);
                setErase(false);
              }}
            />
          ))}
        </div>
        <div className="sketch-widths">
          {WIDTHS.map((w) => (
            <button key={w} type="button" className={width === w ? "width-dot active" : "width-dot"} aria-label={`товщина ${w}`} aria-pressed={width === w} onClick={() => setWidth(w)}>
              <span style={{ width: Math.min(w, 18), height: Math.min(w, 18) }} />
            </button>
          ))}
        </div>
        <div className="sketch-actions">
          <button type="button" className={erase ? "icon-tool active" : "icon-tool"} aria-pressed={erase} aria-label="гумка" title="гумка" onClick={() => setErase((v) => !v)}>
            <Icon name="eraser" size={18} />
          </button>
          <button type="button" className="icon-tool" aria-label="скасувати" title="скасувати" disabled={value.strokes.length === 0} onClick={undo}>
            <Icon name="undo" size={18} />
          </button>
          <button type="button" className="icon-tool" aria-label="повторити" title="повторити" disabled={redo.length === 0} onClick={again}>
            <Icon name="redo" size={18} />
          </button>
          <button
            type="button"
            className="link"
            disabled={value.strokes.length === 0}
            onClick={() => {
              setRedo([]);
              onChange({ ...value, strokes: [] });
            }}
          >
            очистити
          </button>
        </div>
      </div>
      {full && <p className="form-error">малюнок занадто детальний: скасуйте кілька штрихів</p>}
    </div>
  );
}
