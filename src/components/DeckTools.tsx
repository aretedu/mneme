import { useState } from "react";
import type { Api, Deck, Visibility } from "../lib/api";
import { shareLink } from "../lib/files";
import { ImportDialog } from "./ImportDialog";

const VISIBILITY: { value: Visibility; label: string; hint: string }[] = [
  { value: "private", label: "приватний", hint: "бачите лише ви" },
  { value: "shared", label: "за посиланням", hint: "бачать ті, кому ви дали посилання" },
  { value: "public", label: "публічний", hint: "є в реєстрі, будь-хто може скопіювати" },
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
      <div className="choices" role="radiogroup" aria-label="доступ до картоки">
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
  const [importing, setImporting] = useState(false);
  const [message, setMessage] = useState<string | null>(null);

  return (
    <div className="stack">
      <div className="settings-line">
        <div>
          <strong>Експорт</strong>
          <p className="muted small">Увесь набір одним JSON-файлом. Фото записуються як id файлів вашої бібліотеки.</p>
        </div>
        <a className="ghost panel-link" href={api.decks.exportUrl(deck.id)} download>
          завантажити .json
        </a>
      </div>
      <div className="settings-line">
        <div>
          <strong>Імпорт</strong>
          <p className="muted small">Додати картки з JSON-файлу mneme-deck у цей набір. Новий набір з файлу створюйте кнопкою «імпорт» у списку наборів.</p>
        </div>
        <button className="ghost" onClick={() => (setImporting(true), setMessage(null))}>
          додати з JSON
        </button>
      </div>
      {message && <p className="hint">{message}</p>}
      {importing && (
        <ImportDialog
          api={api}
          target={{ kind: "deck", deckId: deck.id, deckName: deck.name }}
          onClose={() => setImporting(false)}
          onImported={(result) => {
            setMessage(`додано карток: ${result.cards}`);
            onImported(result.deckId, result.cards);
          }}
        />
      )}
    </div>
  );
}
