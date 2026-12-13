import { useEffect, useMemo, useRef, useState } from "react";
import {
  DEFAULT_DISPLAY,
  DEFAULT_FONT,
  allFonts,
  applyChoice,
  customFont,
  fontById,
  googleFont,
  loadChoice,
  loadCustom,
  loadPrefs,
  saveChoice,
  savePrefs,
  stack,
  step,
  visibleFonts,
  type FontChoice,
  type FontKind,
  type FontPrefs,
} from "../lib/fonts";

type Target = keyof FontChoice;

const KINDS: { id: FontKind; label: string }[] = [
  { id: "sans", label: "без засічок" },
  { id: "serif", label: "із засічками" },
  { id: "monospace", label: "моноширинний" },
];

export function FontPicker() {
  const [prefs, setPrefs] = useState<FontPrefs>(loadPrefs);
  const fonts = useMemo(() => allFonts(prefs), [prefs]);
  const visible = useMemo(() => visibleFonts(prefs), [prefs]);
  const [choice, setChoice] = useState<FontChoice>(() => loadChoice(allFonts(loadPrefs())));
  const [open, setOpen] = useState(false);
  const [target, setTarget] = useState<Target>("text");
  const [previews, setPreviews] = useState(false);
  const [link, setLink] = useState("");
  const [kind, setKind] = useState<FontKind>("sans");
  const [adding, setAdding] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const root = useRef<HTMLDivElement>(null);

  useEffect(() => {
    void applyChoice(choice, fonts);
    saveChoice(choice);
  }, [choice, fonts]);

  useEffect(() => savePrefs(prefs), [prefs]);

  useEffect(() => {
    if (!open || previews) return;
    void Promise.allSettled(fonts.map((f) => f.load())).then(() => setPreviews(true));
  }, [open, previews, fonts]);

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
  const current = fontById(choice[target], fonts);
  const starred = new Set(prefs.starred);
  const inUse = new Set([choice.text, choice.display]);

  const toggleStar = (id: string) =>
    setPrefs((p) => ({ ...p, starred: starred.has(id) ? p.starred.filter((s) => s !== id) : [...p.starred, id] }));

  const remove = (id: string) => {
    if (inUse.has(id)) return;
    setPrefs((p) =>
      id.startsWith("google:")
        ? { ...p, custom: p.custom.filter((c) => c.id !== id), starred: p.starred.filter((s) => s !== id) }
        : { ...p, hidden: [...p.hidden, id], starred: p.starred.filter((s) => s !== id) },
    );
  };

  const add = async () => {
    const parsed = googleFont(link);
    if (!parsed) {
      setError("вставте посилання на fonts.google.com або назву шрифту");
      return;
    }
    const font = customFont(parsed.family, parsed.url, kind);
    if (fonts.some((f) => f.id === font.id || f.name.toLowerCase() === font.name.toLowerCase())) {
      setPrefs((p) => ({ ...p, hidden: p.hidden.filter((h) => h !== font.id) }));
      setError("цей шрифт уже є у списку");
      return;
    }
    setAdding(true);
    setError(null);
    try {
      await loadCustom(font);
      setPrefs((p) => ({ ...p, custom: [...p.custom, font], starred: [...p.starred, font.id] }));
      setLink("");
    } catch {
      setError(`Google Fonts не знає «${parsed.family}»`);
    } finally {
      setAdding(false);
    }
  };

  return (
    <div className="font-picker" ref={root}>
      {open && (
        <div className="font-panel" role="dialog" aria-label="вибір шрифту">
          <div className="font-panel-head">
            <div className="choices" role="radiogroup" aria-label="що змінювати">
              {(["text", "display"] as const).map((t) => (
                <button key={t} role="radio" aria-checked={target === t} className={target === t ? "choice active" : "choice"} onClick={() => setTarget(t)}>
                  {t === "text" ? "текст" : "заголовки"}
                  <span className="muted small">{fontById(choice[t], fonts).name}</span>
                </button>
              ))}
            </div>
            <div className="font-step">
              <button className="ghost icon-button" aria-label="попередній шрифт" onClick={() => pick(step(current.id, -1, visible))}>
                ‹
              </button>
              <span className="font-current">{current.name}</span>
              <button className="ghost icon-button" aria-label="наступний шрифт" onClick={() => pick(step(current.id, 1, visible))}>
                ›
              </button>
            </div>
          </div>
          <ul className="font-list" aria-label="шрифти">
            {visible.map((f) => (
              <li key={f.id} className={f.id === current.id ? "font-row active" : "font-row"}>
                <button className="font-option" aria-pressed={f.id === current.id} style={previews ? { fontFamily: stack(f) } : undefined} onClick={() => pick(f.id)}>
                  <span>{f.name}</span>
                  <span className="font-sample">Щастя їжджу — quick fox 0123</span>
                </button>
                <button
                  className={starred.has(f.id) ? "font-icon starred" : "font-icon"}
                  aria-pressed={starred.has(f.id)}
                  aria-label={starred.has(f.id) ? `прибрати зірочку з ${f.name}` : `позначити ${f.name} зірочкою`}
                  title={starred.has(f.id) ? "прибрати зірочку" : "в обрані"}
                  onClick={() => toggleStar(f.id)}
                >
                  {starred.has(f.id) ? "★" : "☆"}
                </button>
                <button
                  className="font-icon"
                  aria-label={`прибрати ${f.name} зі списку`}
                  title={inUse.has(f.id) ? "шрифт зараз використовується" : "прибрати зі списку"}
                  disabled={inUse.has(f.id)}
                  onClick={() => remove(f.id)}
                >
                  ×
                </button>
              </li>
            ))}
          </ul>
          <form
            className="font-add"
            onSubmit={(e) => {
              e.preventDefault();
              void add();
            }}
          >
            <input
              className="field compact"
              placeholder="посилання з fonts.google.com або назва"
              aria-label="новий шрифт з Google Fonts"
              value={link}
              onChange={(e) => {
                setLink(e.target.value);
                setError(null);
              }}
            />
            <select className="field compact" aria-label="тип шрифту" value={kind} onChange={(e) => setKind(e.target.value as FontKind)}>
              {KINDS.map((k) => (
                <option key={k.id} value={k.id}>
                  {k.label}
                </option>
              ))}
            </select>
            <button className="primary" type="submit" disabled={adding || !link.trim()}>
              {adding ? "…" : "додати"}
            </button>
          </form>
          {error && <p className="form-error">{error}</p>}
          <div className="font-foot">
            <button className="link" onClick={() => setChoice({ text: DEFAULT_FONT, display: DEFAULT_DISPLAY })}>
              скинути вибір
            </button>
            {prefs.hidden.length > 0 && (
              <button className="link" onClick={() => setPrefs((p) => ({ ...p, hidden: [] }))}>
                повернути приховані ({prefs.hidden.length})
              </button>
            )}
          </div>
        </div>
      )}
      <button className="font-toggle" aria-expanded={open} aria-haspopup="dialog" aria-label="шрифти" title="шрифти" onClick={() => setOpen(!open)}>
        Aa
      </button>
    </div>
  );
}
