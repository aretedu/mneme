import { useEffect, useRef, useState } from "react";
import type { Api, CardImage, CardInput, Deck, Doc } from "../lib/api";
import { emptyDoc, hasVisible, isPlainDoc, plainText } from "../lib/content";
import { IMAGE_TYPES, imageProblem } from "../lib/files";
import { usePlugins } from "../lib/plugins";
import { SideEditor } from "./SideEditor";

export type ImageChange = { kind: "keep" } | { kind: "set"; file: File } | { kind: "remove" };

type Props = {
  api: Api;
  deckId: string;
  initial?: { front: Doc; back: Doc; image?: CardImage | null };
  decks?: Deck[];
  submitLabel: string;
  keepOpenLabel?: string;
  onSubmit: (input: CardInput, image: ImageChange, keepOpen: boolean) => Promise<void>;
  onCancel?: () => void;
  autoFocus?: boolean;
};

export function CardForm({ api, deckId, initial, decks, submitLabel, keepOpenLabel, onSubmit, onCancel, autoFocus }: Props) {
  const plugins = usePlugins(api);
  const [front, setFront] = useState<Doc>(initial?.front ?? emptyDoc());
  const [back, setBack] = useState<Doc>(initial?.back ?? emptyDoc());
  const [generation, setGeneration] = useState(0);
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
  const canSubmit = hasVisible(front) && hasVisible(back) && !busy;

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

  const submit = async (e: { preventDefault(): void }, keepOpen = false) => {
    e.preventDefault();
    if (!canSubmit) return;
    setBusy(true);
    setError(null);
    try {
      const input: CardInput =
        isPlainDoc(front) && isPlainDoc(back)
          ? { deckId: targetDeck, title: plainText(front), content: plainText(back) }
          : { deckId: targetDeck, front, back };
      await onSubmit(input, image, keepOpen);
      if (!initial) {
        setFront(emptyDoc());
        setBack(emptyDoc());
        setGeneration((g) => g + 1);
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
      <div className="side-label small muted">питання</div>
      <SideEditor key={`f${generation}`} api={api} doc={front} plugins={plugins} placeholder="питання" onChange={setFront} autoFocus={autoFocus} />
      <div className="side-label small muted">відповідь</div>
      <SideEditor key={`b${generation}`} api={api} doc={back} plugins={plugins} placeholder="відповідь" onChange={setBack} />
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
        {keepOpenLabel && (
          <button type="button" className="ghost" disabled={!canSubmit} onClick={(e) => void submit(e, true)}>
            {keepOpenLabel}
          </button>
        )}
        <button type="submit" className="primary" disabled={!canSubmit}>
          {busy ? "…" : submitLabel}
        </button>
      </div>
    </form>
  );
}
