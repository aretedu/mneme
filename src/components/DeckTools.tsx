import { useRef, useState } from "react";
import type { Api, Deck, TransferFormat, Visibility } from "../lib/api";
import { baseName, formatOf, shareLink } from "../lib/files";

const VISIBILITY: { value: Visibility; label: string; hint: string }[] = [
  { value: "private", label: "приватна", hint: "бачите лише ви" },
  { value: "shared", label: "за посиланням", hint: "бачать ті, кому ви дали посилання" },
  { value: "public", label: "публічна", hint: "є в бібліотеці, будь-хто може скопіювати" },
];

const EXPORTS: { format: TransferFormat; label: string }[] = [
  { format: "zip", label: "zip з фото" },
  { format: "csv", label: "csv" },
  { format: "tsv", label: "tsv" },
  { format: "json", label: "json" },
  { format: "yaml", label: "yaml" },
];

type ShareProps = {
  api: Api;
  deck: Deck;
  onChange: (deck: Deck) => void;
};

export function SharePanel({ api, deck, onChange }: ShareProps) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);
  const link = deck.shareToken ? shareLink(window.location.origin, deck.shareToken) : null;

  const run = async (action: () => Promise<Deck>) => {
    setBusy(true);
    setError(null);
    setCopied(false);
    try {
      onChange(await action());
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="panel">
      <div className="choices" role="radiogroup" aria-label="доступ до колоди">
        {VISIBILITY.map((v) => (
          <button
            key={v.value}
            role="radio"
            aria-checked={deck.visibility === v.value}
            className={deck.visibility === v.value ? "choice active" : "choice"}
            disabled={busy}
            onClick={() => deck.visibility !== v.value && void run(() => api.decks.setVisibility(deck.id, v.value))}
          >
            <span>{v.label}</span>
            <span className="muted small">{v.hint}</span>
          </button>
        ))}
      </div>
      {link && (
        <div className="share-link">
          <input className="field compact mono" readOnly value={link} onFocus={(e) => e.target.select()} aria-label="посилання" />
          <button
            className="link"
            onClick={() => {
              void navigator.clipboard?.writeText(link).then(() => setCopied(true));
            }}
          >
            {copied ? "скопійовано" : "копіювати"}
          </button>
          <button className="link" disabled={busy} onClick={() => void run(() => api.decks.rotateShareLink(deck.id))}>
            нове посилання
          </button>
        </div>
      )}
      {deck.visibility === "public" && <p className="muted small">копій: {deck.copies}</p>}
      {error && <p className="form-error">{error}</p>}
    </div>
  );
}

type FilesProps = {
  api: Api;
  deck: Deck;
  onImported: (deckId: string, cards: number) => void;
};

export function FilesPanel({ api, deck, onImported }: FilesProps) {
  const input = useRef<HTMLInputElement>(null);
  const [intoCurrent, setIntoCurrent] = useState(false);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  const upload = async (file: File | undefined) => {
    if (!file) return;
    const format = formatOf(file.name);
    if (!format) {
      setError("Підходять файли .csv, .tsv, .json, .yaml або .zip.");
      return;
    }
    setBusy(true);
    setError(null);
    setMessage(null);
    try {
      const result = await api.decks.importFile(file, format, intoCurrent ? { deckId: deck.id } : { name: baseName(file.name) });
      setMessage(`імпортовано карток: ${result.cards}`);
      onImported(result.deckId, result.cards);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
      if (input.current) input.current.value = "";
    }
  };

  return (
    <div className="panel">
      <div className="files-row">
        <span className="muted small">експорт:</span>
        {EXPORTS.map((e) => (
          <a key={e.format} className="link" href={api.decks.exportUrl(deck.id, e.format)} download>
            {e.label}
          </a>
        ))}
      </div>
      <div className="files-row">
        <span className="muted small">імпорт:</span>
        <input
          ref={input}
          type="file"
          accept=".csv,.tsv,.txt,.json,.yaml,.yml,.zip"
          hidden
          onChange={(e) => void upload(e.target.files?.[0])}
        />
        <button className="link" disabled={busy} onClick={() => input.current?.click()}>
          {busy ? "завантаження…" : "вибрати файл"}
        </button>
        <label className="muted small check">
          <input type="checkbox" checked={intoCurrent} onChange={(e) => setIntoCurrent(e.target.checked)} />
          додати в «{deck.name}», а не в нову колоду
        </label>
      </div>
      {message && <p className="muted small">{message}</p>}
      {error && <p className="form-error">{error}</p>}
    </div>
  );
}
