import { lazy, Suspense, useEffect, useRef, useState } from "react";
import { ApiError, type Api, type Deck, type DeckDocument, type DocumentPlan } from "../lib/api";
import { formatJson } from "../lib/deckSchema";
import { AssistantPanel } from "./AssistantPanel";
import { isEmptyPlan, jsonProblem, planLines } from "../lib/document";

const CodeEditor = lazy(() => import("./CodeEditor"));

const SHOWN_DELETED = 8;

type Phase = "loading" | "edit" | "review" | "saving";

type Props = {
  api: Api;
  deck: Deck;
  embedded?: boolean;
  onApplied: () => void;
  onClose: () => void;
};

export function DocumentEditor({ api, deck, embedded, onApplied, onClose }: Props) {
  const [phase, setPhase] = useState<Phase>("loading");
  const [original, setOriginal] = useState<DeckDocument | null>(null);
  const [text, setText] = useState("");
  const [plan, setPlan] = useState<DocumentPlan | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [stale, setStale] = useState(false);
  const [saved, setSaved] = useState(false);
  const [issues, setIssues] = useState(0);
  const latest = useRef(text);
  latest.current = text;

  useEffect(() => {
    let cancelled = false;
    api.decks
      .document(deck.id)
      .then((doc) => {
        if (cancelled) return;
        setOriginal(doc);
        setText(doc.text);
        setPhase("edit");
      })
      .catch((e) => !cancelled && setError(e instanceof Error ? e.message : String(e)));
    return () => {
      cancelled = true;
    };
  }, [api, deck.id]);

  const fail = (e: unknown) => {
    if (e instanceof ApiError && e.status === 412) {
      setStale(true);
      setError("Колоду змінили, поки ви редагували.");
    } else {
      setError(e instanceof Error ? e.message : String(e));
    }
  };

  const review = async () => {
    if (!original) return;
    const current = latest.current;
    const problem = jsonProblem(current);
    setSaved(false);
    if (problem) {
      setError(problem);
      return;
    }
    setError(null);
    try {
      const next = await api.decks.planDocument(deck.id, { text: current, version: original.version });
      setPlan(next);
      setPhase("review");
    } catch (e) {
      fail(e);
    }
  };

  const apply = async () => {
    if (!original) return;
    setPhase("saving");
    setError(null);
    try {
      const applied = await api.decks.applyDocument(deck.id, { text, version: original.version });
      setOriginal(applied.document);
      setText(applied.document.text);
      setPlan(null);
      setSaved(true);
      setPhase("edit");
      onApplied();
    } catch (e) {
      setPhase("review");
      fail(e);
    }
  };

  const refresh = async (keepEdits: boolean) => {
    try {
      const doc = await api.decks.document(deck.id);
      setOriginal(doc);
      if (!keepEdits) setText(doc.text);
      setStale(false);
      setError(null);
      setPlan(null);
      setPhase("edit");
    } catch (e) {
      fail(e);
    }
  };

  const format = () => {
    const current = latest.current;
    const formatted = formatJson(current);
    if (formatted === null) {
      setError(jsonProblem(current));
      return;
    }
    if (formatted !== current) {
      latest.current = formatted;
      setText(formatted);
      setSaved(false);
    }
  };

  const changed = original !== null && text !== original.text;

  return (
    <section className="stack editor">
      {!embedded && (
        <div className="list-head">
          <h2 className="section-title">{deck.name}</h2>
          <button className="link" onClick={onClose}>
            закрити
          </button>
        </div>
      )}
      <p className="muted small editor-hint">
        Уся колода як JSON. Картка без <code>id</code> буде створена, картка, якої немає в документі, буде видалена разом із
        прогресом повторень, а без рядка <code>image</code> картка втратить фото. У <code>image</code> можна вписати id файлу з
        бібліотеки або https-посилання на зображення.
      </p>

      {phase === "loading" ? (
        !error && <p className="empty">завантаження…</p>
      ) : (
        <Suspense fallback={<div className="field code-fallback" aria-busy="true" />}>
          <CodeEditor
            value={text}
            mode="edit"
            label="колода в JSON"
            readOnly={phase !== "edit"}
            onChange={(next) => {
              latest.current = next;
              setText(next);
              setSaved(false);
              if (!stale) setError(null);
            }}
            onSubmit={() => void review()}
            onFormat={format}
            onIssues={setIssues}
          />
        </Suspense>
      )}

      {error && (
        <div className="notice" role="alert">
          <span>{error}</span>
          {stale && (
            <>
              <button className="link" onClick={() => void refresh(true)}>
                залишити мої правки
              </button>
              <button className="link" onClick={() => void refresh(false)}>
                відкрити свіжу версію
              </button>
            </>
          )}
        </div>
      )}

      {phase === "edit" && (
        <AssistantPanel
          api={api}
          mode="edit"
          document={text}
          onApply={(next) => {
            latest.current = next;
            setText(next);
            setSaved(false);
          }}
        />
      )}

      {phase === "review" || phase === "saving" ? (
        plan && <PlanView plan={plan} busy={phase === "saving"} onApply={() => void apply()} onBack={() => setPhase("edit")} />
      ) : (
        phase === "edit" && (
          <div className="editor-toolbar">
            <span className="hint">{saved ? "збережено" : "Ctrl+Enter — переглянути зміни · Shift+Alt+F — форматувати"}</span>
            <span className={issues ? "issues-badge" : "issues-badge ok"}>{issues ? `помилок: ${issues}` : "без помилок"}</span>
            <button className="ghost" onClick={format}>
              форматувати
            </button>
            <button className="ghost" disabled={!changed} onClick={() => original && setText(original.text)}>
              скинути
            </button>
            <button className="primary" disabled={!changed || stale} onClick={() => void review()}>
              переглянути зміни
            </button>
          </div>
        )
      )}
    </section>
  );
}

type PlanProps = {
  plan: DocumentPlan;
  busy: boolean;
  onApply: () => void;
  onBack: () => void;
};

function PlanView({ plan, busy, onApply, onBack }: PlanProps) {
  const empty = isEmptyPlan(plan);
  const hidden = plan.deleted.length - SHOWN_DELETED;

  return (
    <div className="panel plan">
      {empty ? (
        <p className="muted">Змін немає.</p>
      ) : (
        <ul className="plan-lines">
          {planLines(plan).map((line) => (
            <li key={line}>{line}</li>
          ))}
        </ul>
      )}
      {plan.deleted.length > 0 && (
        <div className="plan-deleted">
          <p className="form-error">Ці картки буде видалено разом з прогресом повторень:</p>
          <ul>
            {plan.deleted.slice(0, SHOWN_DELETED).map((card) => (
              <li key={card.id}>{card.question}</li>
            ))}
          </ul>
          {hidden > 0 && <p className="muted small">і ще {hidden}</p>}
        </div>
      )}
      <div className="row">
        <button className="ghost" disabled={busy} onClick={onBack}>
          назад до редагування
        </button>
        {!empty && (
          <button className={plan.deleted.length > 0 ? "primary danger" : "primary"} disabled={busy} onClick={onApply}>
            {busy ? "…" : "застосувати"}
          </button>
        )}
      </div>
    </div>
  );
}
