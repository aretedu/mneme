import { useEffect, useRef, useState } from "react";
import type { CardImage, CardInput, Deck } from "../lib/api";
import { IMAGE_TYPES, imageProblem } from "../lib/files";

export type ImageChange = { kind: "keep" } | { kind: "set"; file: File } | { kind: "remove" };

type Props = {
  deckId: string;
  initial?: { title: string; content: string; image?: CardImage | null };
  decks?: Deck[];
  submitLabel: string;
  onSubmit: (input: CardInput, image: ImageChange) => Promise<void>;
  onCancel?: () => void;
  autoFocus?: boolean;
};

export function CardForm({ deckId, initial, decks, submitLabel, onSubmit, onCancel, autoFocus }: Props) {
  const [title, setTitle] = useState(initial?.title ?? "");
  const [content, setContent] = useState(initial?.content ?? "");
  const [targetDeck, setTargetDeck] = useState(deckId);
  const [image, setImage] = useState<ImageChange>({ kind: "keep" });
  const [preview, setPreview] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const fileInput = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (image.kind !== "set") {
      setPreview(null);
      return;
    }
    const url = URL.createObjectURL(image.file);
    setPreview(url);
    return () => URL.revokeObjectURL(url);
  }, [image]);

  const shownImage = image.kind === "set" ? preview : image.kind === "remove" ? null : (initial?.image?.url ?? null);
  const canSubmit = title.trim() !== "" && content.trim() !== "" && !busy;

  const pick = (file: File | undefined) => {
    if (!file) return;
    const problem = imageProblem(file);
    if (problem) {
      setError(problem);
      return;
    }
    setError(null);
    setImage({ kind: "set", file });
  };

  const submit = async (e: { preventDefault(): void }) => {
    e.preventDefault();
    if (!canSubmit) return;
    setBusy(true);
    setError(null);
    try {
      await onSubmit({ deckId: targetDeck, title, content }, image);
      if (!initial) {
        setTitle("");
        setContent("");
        setImage({ kind: "keep" });
        if (fileInput.current) fileInput.current.value = "";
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
      {shownImage && (
        <div className="image-field">
          <img className="thumb" src={shownImage} alt="фото картки" />
          <button type="button" className="link" onClick={() => setImage(initial?.image ? { kind: "remove" } : { kind: "keep" })}>
            прибрати фото
          </button>
        </div>
      )}
      {error && <p className="form-error">{error}</p>}
      <div className="row">
        <input
          ref={fileInput}
          type="file"
          accept={IMAGE_TYPES.join(",")}
          hidden
          onChange={(e) => pick(e.target.files?.[0])}
        />
        <button type="button" className="link" onClick={() => fileInput.current?.click()}>
          {shownImage ? "інше фото" : "+ фото"}
        </button>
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
