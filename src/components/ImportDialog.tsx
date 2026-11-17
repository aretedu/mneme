import { lazy, Suspense, useRef, useState } from "react";
import type { Api, Imported } from "../lib/api";
import { jsonProblem } from "../lib/document";
import { documentFileProblem } from "../lib/files";
import { AssistantPanel } from "./AssistantPanel";
import { Modal } from "./Modal";

const CodeEditor = lazy(() => import("./CodeEditor"));

type Target = { kind: "new"; folderId: string | null } | { kind: "deck"; deckId: string; deckName: string };

type Props = {
  api: Api;
  target: Target;
  onClose: () => void;
  onImported: (result: Imported) => Promise<void> | void;
};

export function ImportDialog({ api, target, onClose, onImported }: Props) {
  const input = useRef<HTMLInputElement>(null);
  const [text, setText] = useState("");
  const [fileName, setFileName] = useState<string | null>(null);
  const [name, setName] = useState("");
  const [busy, setBusy] = useState(false);
  const [problems, setProblems] = useState<string[]>([]);

  const pick = async (file: File | undefined) => {
    if (!file) return;
    const problem = documentFileProblem(file);
    if (problem) {
      setProblems([problem]);
      return;
    }
    setProblems([]);
    setFileName(file.name);
    setText(await file.text());
    if (input.current) input.current.value = "";
  };

  const run = async () => {
    const syntax = jsonProblem(text);
    if (syntax) {
      setProblems([syntax]);
      return;
    }
    setBusy(true);
    setProblems([]);
    try {
      const result =
        target.kind === "new"
          ? await api.decks.importDocument(text, { folderId: target.folderId, name: name.trim() || undefined })
          : await api.decks.importDocument(text, { deckId: target.deckId });
      await onImported(result);
      onClose();
    } catch (e) {
      const message = e instanceof Error ? e.message : String(e);
      setProblems(message.split(/;\s+/).filter(Boolean));
      setBusy(false);
    }
  };

  return (
    <Modal
      title={target.kind === "new" ? "Імпорт колоди" : `Додати картки в «${target.deckName}»`}
      onClose={onClose}
      wide
      footer={
        <>
          <button className="ghost" onClick={onClose}>
            скасувати
          </button>
          <button className="primary" disabled={!text.trim() || busy} onClick={() => void run()}>
            {busy ? "імпортую…" : target.kind === "new" ? "створити колоду" : "додати картки"}
          </button>
        </>
      }
    >
      <div className="stack import-dialog">
        <p className="muted small">
          Формат mneme-deck: <code>{'{"format":"mneme-deck","version":1,"deck":{…},"cards":[…]}'}</code>. Фото — id файлу з бібліотеки або публічне https-посилання.
        </p>
        <div className="row">
          <input ref={input} type="file" accept=".json,application/json" hidden onChange={(e) => void pick(e.target.files?.[0])} />
          <button className="ghost" disabled={busy} onClick={() => input.current?.click()}>
            вибрати .json
          </button>
          {fileName && <span className="muted small">{fileName}</span>}
        </div>
        <div className="field-label">
          <span className="small muted">або вставте JSON</span>
          <Suspense fallback={<div className="field code-fallback" aria-busy="true" />}>
            <CodeEditor
              value={text}
              mode="import"
              label="колода в JSON для імпорту"
              placeholder='{"format":"mneme-deck","version":1,"deck":{"name":"Слова"},"cards":[{"question":"cat","answer":"кіт"}]}'
              onChange={(next) => {
                setText(next);
                setFileName(null);
              }}
              onSubmit={() => void run()}
            />
          </Suspense>
        </div>
        <AssistantPanel api={api} mode="import" document={text} onApply={(next) => (setText(next), setFileName(null))} />
        <p className="muted small">
          Або згенеруйте JSON у своєму чаті з ШІ: дайте йому <a href="/skill/SKILL.md" target="_blank" rel="noopener">SKILL.md</a> чи <a href="/skill/mneme-decks-skill.zip" download>навичку mneme</a>.
        </p>
        {target.kind === "new" && (
          <label className="field-label">
            <span className="small muted">назва колоди (за замовчуванням — з файлу)</span>
            <input className="field" value={name} maxLength={200} onChange={(e) => setName(e.target.value)} />
          </label>
        )}
        {problems.length > 0 && (
          <ul className="form-error problem-list" role="alert">
            {problems.map((p, i) => (
              <li key={i}>{p}</li>
            ))}
          </ul>
        )}
      </div>
    </Modal>
  );
}
