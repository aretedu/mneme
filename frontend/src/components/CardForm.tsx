import { useState } from "react";
import type { CardInput, Deck } from "../lib/api";

type Props = {
  deckId: string;
  initial?: { title: string; content: string };
  decks?: Deck[];
  submitLabel: string;
  onSubmit: (input: CardInput) => Promise<void>;
  onCancel?: () => void;
  autoFocus?: boolean;
};

export function CardForm({ deckId, initial, decks, submitLabel, onSubmit, onCancel, autoFocus }: Props) {
  const [title, setTitle] = useState(initial?.title ?? "");
  const [content, setContent] = useState(initial?.content ?? "");
  const [targetDeck, setTargetDeck] = useState(deckId);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const canSubmit = title.trim() !== "" && content.trim() !== "" && !busy;

  const submit = async (e: { preventDefault(): void }) => {
    e.preventDefault();
    if (!canSubmit) return;
    setBusy(true);
    setError(null);
    try {
      await onSubmit({ deckId: targetDeck, title, content });
      if (!initial) {
        setTitle("");
        setContent("");
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  return (
    <form
      className="card-form"
      onSubmit={submit}
      onKeyDown={(e) => {
        if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) void submit(e);
        if (e.key === "Escape" && onCancel) onCancel();
      }}
    >
      <input
        className="field title-field"
        placeholder="питання"
        value={title}
        onChange={(e) => setTitle(e.target.value)}
        autoFocus={autoFocus}
        maxLength={5000}
      />
      <textarea
        className="field"
        placeholder="відповідь"
        rows={3}
        value={content}
        onChange={(e) => setContent(e.target.value)}
        maxLength={5000}
      />
      {error && <p className="form-error">{error}</p>}
      <div className="row">
        {decks && decks.length > 1 ? (
          <select
            className="field compact deck-select"
            value={targetDeck}
            onChange={(e) => setTargetDeck(e.target.value)}
            aria-label="колода"
          >
            {decks.map((d) => (
              <option key={d.id} value={d.id}>
                {d.name}
              </option>
            ))}
          </select>
        ) : (
          <span className="hint">ctrl + enter</span>
        )}
        {onCancel && (
          <button type="button" className="ghost" onClick={onCancel}>
            скасувати
          </button>
        )}
        <button type="submit" className="primary" disabled={!canSubmit}>
          {busy ? "…" : submitLabel}
        </button>
      </div>
    </form>
  );
}
