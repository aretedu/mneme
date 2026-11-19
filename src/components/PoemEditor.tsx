import { useEffect, useState } from "react";
import type { Api, Folder, Poem, PoemInput } from "../lib/api";
import { folderPath } from "../lib/decks";
import { navigate } from "../lib/route";
import { PoemBreadcrumbs } from "./PoemBrowser";

type Props = {
  api: Api;
  folders: Folder[];
  folderId: string | null;
  poemId: string | null;
  onSaved: () => Promise<void>;
};

const EMPTY: PoemInput = { title: "", author: "", authorship: "other", language: "", source: "", text: "", voice: "" };

export function PoemEditor({ api, folders, folderId, poemId, onSaved }: Props) {
  const [poem, setPoem] = useState<Poem | null>(null);
  const [input, setInput] = useState<PoemInput>(EMPTY);
  const [autoStress, setAutoStress] = useState(true);
  const [busy, setBusy] = useState(false);
  const [loading, setLoading] = useState(poemId !== null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!poemId) return;
    let cancelled = false;
    api.poetry
      .poem(poemId)
      .then((p) => {
        if (cancelled) return;
        setPoem(p);
        setInput({ title: p.title, author: p.author, authorship: p.authorship, language: p.language, source: p.source, text: p.text, voice: p.voice });
      })
      .catch((e) => !cancelled && setError(e instanceof Error ? e.message : String(e)))
      .finally(() => !cancelled && setLoading(false));
    return () => {
      cancelled = true;
    };
  }, [api, poemId]);

  const set = <K extends keyof PoemInput>(key: K, value: PoemInput[K]) => setInput((prev) => ({ ...prev, [key]: value }));

  const save = async () => {
    if (!input.text.trim() || busy) return;
    setBusy(true);
    setError(null);
    try {
      const saved = poem
        ? await api.poetry.update(poem.id, { ...input, version: poem.version, autoStress })
        : await api.poetry.create({ ...input, folderId, autoStress });
      await onSaved();
      navigate({ page: "poem", poem: saved.id, tab: "text" }, true);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      setBusy(false);
    }
  };

  if (loading) return <p className="empty">завантаження…</p>;

  const path = folderPath(folders, poem ? poem.folderId : folderId);

  return (
    <section className="stack poem-editor">
      <div className="page-head">
        <PoemBreadcrumbs path={path} poem={poem ? poem.title : "новий вірш"} />
      </div>
      <h1 className="section-title">{poem ? "Редагування" : "Новий вірш"}</h1>

      <div className="panel poem-form">
        <label className="field-label">
          <span className="small muted">назва (якщо порожня, береться перший рядок)</span>
          <input className="field" value={input.title} maxLength={200} onChange={(e) => set("title", e.target.value)} />
        </label>
        <div className="poem-form-row">
          <label className="field-label">
            <span className="small muted">автор</span>
            <input className="field" value={input.author} maxLength={200} onChange={(e) => set("author", e.target.value)} placeholder={input.authorship === "own" ? "ваше ім'я або псевдонім" : "наприклад, Леся Українка"} />
          </label>
          <fieldset className="field-label authorship">
            <legend className="small muted">авторство</legend>
            <label className="check">
              <input type="radio" name="authorship" checked={input.authorship === "other"} onChange={() => set("authorship", "other")} /> чужий вірш
            </label>
            <label className="check">
              <input type="radio" name="authorship" checked={input.authorship === "own"} onChange={() => set("authorship", "own")} /> мій вірш
            </label>
          </fieldset>
        </div>
        <div className="poem-form-row">
          <label className="field-label">
            <span className="small muted">мова</span>
            <select className="field" value={input.language} onChange={(e) => set("language", e.target.value as PoemInput["language"])}>
              <option value="">визначити автоматично</option>
              <option value="uk">українська</option>
              <option value="en">англійська</option>
            </select>
          </label>
          <label className="field-label">
            <span className="small muted">джерело (збірка, рік, посилання)</span>
            <input className="field" value={input.source} maxLength={500} onChange={(e) => set("source", e.target.value)} />
          </label>
        </div>
        <label className="field-label">
          <span className="small muted">текст: строфи розділяйте порожнім рядком; наголос можна поставити плюсом перед голосною, як з+амок</span>
          <textarea className="field poem-text-field" value={input.text} rows={16} onChange={(e) => set("text", e.target.value)} spellCheck={false} />
        </label>
        <label className="check">
          <input type="checkbox" checked={autoStress} onChange={(e) => setAutoStress(e.target.checked)} /> автоматично розставити наголоси (для української; спірні слова залишаться для вас)
        </label>
        {error && <p className="form-error">{error}</p>}
        <div className="row">
          <button className="ghost" onClick={() => (poem ? navigate({ page: "poem", poem: poem.id, tab: "text" }) : navigate({ page: "poems", folder: folderId }))}>
            скасувати
          </button>
          <button className="primary" disabled={busy || !input.text.trim()} onClick={() => void save()}>
            {busy ? "…" : "зберегти"}
          </button>
        </div>
      </div>
    </section>
  );
}
