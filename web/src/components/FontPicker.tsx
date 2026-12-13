import { useEffect, useRef, useState } from "react";
import { DEFAULT_DISPLAY, DEFAULT_FONT, FONTS, applyChoice, fontById, loadChoice, saveChoice, stack, step, type FontChoice } from "../lib/fonts";

type Target = keyof FontChoice;

export function FontPicker() {
  const [choice, setChoice] = useState<FontChoice>(loadChoice);
  const [open, setOpen] = useState(false);
  const [target, setTarget] = useState<Target>("text");
  const [previews, setPreviews] = useState(false);
  const root = useRef<HTMLDivElement>(null);

  useEffect(() => {
    void applyChoice(choice);
    saveChoice(choice);
  }, [choice]);

  useEffect(() => {
    if (!open || previews) return;
    void Promise.all(FONTS.map((f) => f.load())).then(() => setPreviews(true));
  }, [open, previews]);

  useEffect(() => {
    if (!open) return;
    const onPointer = (e: PointerEvent) => {
      if (root.current && !root.current.contains(e.target as Node)) setOpen(false);
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setOpen(false);
    };
    document.addEventListener("pointerdown", onPointer);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("pointerdown", onPointer);
      document.removeEventListener("keydown", onKey);
    };
  }, [open]);

  const pick = (id: string) => setChoice((prev) => ({ ...prev, [target]: id }));
  const current = fontById(choice[target]);

  return (
    <div className="font-picker" ref={root}>
      <button className="font-toggle" aria-expanded={open} aria-haspopup="dialog" onClick={() => setOpen(!open)}>
        <span className="font-toggle-icon" aria-hidden>
          Aa
        </span>
        шрифти
      </button>
      {open && (
        <div className="font-panel" role="dialog" aria-label="вибір шрифту">
          <div className="font-panel-head">
            <div className="choices" role="radiogroup" aria-label="що змінювати">
              {(["text", "display"] as const).map((t) => (
                <button key={t} role="radio" aria-checked={target === t} className={target === t ? "choice active" : "choice"} onClick={() => setTarget(t)}>
                  {t === "text" ? "текст" : "заголовки"}
                </button>
              ))}
            </div>
            <div className="font-step">
              <button className="ghost icon-button" aria-label="попередній шрифт" onClick={() => pick(step(current.id, -1))}>
                ‹
              </button>
              <span className="font-current">{current.name}</span>
              <button className="ghost icon-button" aria-label="наступний шрифт" onClick={() => pick(step(current.id, 1))}>
                ›
              </button>
            </div>
          </div>
          <ul className="font-list" role="listbox" aria-label="шрифти">
            {FONTS.map((f) => (
              <li key={f.id}>
                <button
                  role="option"
                  aria-selected={f.id === current.id}
                  className={f.id === current.id ? "font-option active" : "font-option"}
                  style={previews ? { fontFamily: stack(f) } : undefined}
                  onClick={() => pick(f.id)}
                >
                  <span>{f.name}</span>
                  <span className="font-sample">Щастя їжджу — quick fox 0123</span>
                </button>
              </li>
            ))}
          </ul>
          <button className="link" onClick={() => setChoice({ text: DEFAULT_FONT, display: DEFAULT_DISPLAY })}>
            скинути
          </button>
        </div>
      )}
    </div>
  );
}
