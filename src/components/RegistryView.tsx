import { useEffect, useState } from "react";
import type { Api, PluginManifest, RegistryDeck, RegistryDetail } from "../lib/api";
import { DrumItem, TiltSurface } from "./Drum";
import { DocView } from "./DocView";

const PAGE = 20;

type Props = {
  api: Api;
  onCopied: (deckId: string) => void;
};

export function RegistryView({ api, onCopied }: Props) {
  const [query, setQuery] = useState("");
  const [decks, setDecks] = useState<RegistryDeck[]>([]);
  const [more, setMore] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [open, setOpen] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    const timer = setTimeout(async () => {
      setLoading(true);
      setError(null);
      try {
        const page = await api.registry.browse(query.trim(), PAGE + 1, 0);
        if (cancelled) return;
        setDecks(page.slice(0, PAGE));
        setMore(page.length > PAGE);
      } catch (e) {
        if (!cancelled) setError(e instanceof Error ? e.message : String(e));
      } finally {
        if (!cancelled) setLoading(false);
      }
    }, 250);
    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
  }, [api, query]);

  const loadMore = async () => {
    try {
      const page = await api.registry.browse(query.trim(), PAGE + 1, decks.length);
      setDecks((prev) => [...prev, ...page.slice(0, PAGE)]);
      setMore(page.length > PAGE);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  };

  if (open) {
    return (
      <DeckPreview
        load={() => api.registry.deck(open)}
        copy={() => api.registry.copy(open)}
        onBack={() => setOpen(null)}
        onCopied={onCopied}
      />
    );
  }

  return (
    <section className="stack">
      <div className="list-head">
        <h2 className="section-title">реєстр</h2>
        <input
          className="field search"
          placeholder="пошук"
          value={query}
          maxLength={100}
          onChange={(e) => setQuery(e.target.value)}
          aria-label="пошук колод"
        />
      </div>
      {error && <p className="form-error">{error}</p>}
      {!query && <PluginShelf api={api} />}
      {loading && decks.length === 0 ? (
        <p className="empty">завантаження…</p>
      ) : decks.length === 0 ? (
        <p className="empty">{query ? "Нічого не знайдено." : "Поки що ніхто не опублікував колод."}</p>
      ) : (
        <ul className="shelf">
          {decks.map((deck) => (
            <li key={deck.id} className="shelf-cell">
              <TiltSurface className="shelf-item">
              <div className="shelf-stack" data-thickness={thickness(deck.cards)}>
              <button className="card-body library-item" onClick={() => setOpen(deck.id)}>
                <h3>{deck.name}</h3>
                {deck.description && <p>{deck.description}</p>}
                <span className="meta">
                  <span>{deck.author?.displayName ?? "невідомий автор"}</span>
                  <span>карток: {deck.cards}</span>
                  <span>копій: {deck.copies}</span>
                  {deck.origin && <span>на основі колоди {deck.origin.author?.displayName ?? "іншого автора"}</span>}
                </span>
              </button>
            </div>
              </TiltSurface>
            </li>
          ))}
        </ul>
      )}
      {more && (
        <button className="ghost" onClick={() => void loadMore()}>
          ще
        </button>
      )}
    </section>
  );
}

type PreviewProps = {
  load: () => Promise<RegistryDetail>;
  copy: () => Promise<{ deckId: string; cards: number }>;
  onBack?: () => void;
  onCopied: (deckId: string) => void;
};

export function DeckPreview({ load, copy, onBack, onCopied }: PreviewProps) {
  const [deck, setDeck] = useState<RegistryDetail | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    let cancelled = false;
    load()
      .then((d) => !cancelled && setDeck(d))
      .catch((e) => !cancelled && setError(e instanceof Error ? e.message : String(e)));
    return () => {
      cancelled = true;
    };
  }, [load]);

  const doCopy = async () => {
    setBusy(true);
    setError(null);
    try {
      const copied = await copy();
      onCopied(copied.deckId);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      setBusy(false);
    }
  };

  return (
    <section className="stack">
      {onBack && (
        <button className="link back" onClick={onBack}>
          до реєстру
        </button>
      )}
      {error && <p className="form-error">{error}</p>}
      {!deck ? (
        !error && <p className="empty">завантаження…</p>
      ) : (
        <>
          <div className="preview-head">
            <div>
              <h2 className="section-title">{deck.name}</h2>
              {deck.description && <p className="muted">{deck.description}</p>}
              <p className="meta">
                <span>автор: {deck.author?.displayName ?? "невідомий"}</span>
                {deck.origin && <span>на основі колоди {deck.origin.author?.displayName ?? "іншого автора"}</span>}
                <span>карток: {deck.cards}</span>
              </p>
            </div>
            <button className="primary" disabled={busy} onClick={() => void doCopy()}>
              {busy ? "…" : "скопіювати собі"}
            </button>
          </div>
          <ul className="drum-list">
            {deck.cardList.map((card) => (
              <li key={card.id} className="drum-row">
                <DrumItem>
                  <TiltSurface className="card-tile">
                    {card.image && <img className="card-thumb" src={card.image.url} alt="" loading="lazy" />}
                    <div className="card-body">
                      <DocView doc={card.front} className="doc-front" />
                      <DocView doc={card.back} className="doc-back" />
                    </div>
                  </TiltSurface>
                </DrumItem>
              </li>
            ))}
          </ul>
          {deck.truncated && <p className="muted small">показано перші {deck.cardList.length} карток</p>}
        </>
      )}
    </section>
  );
}

function thickness(cards: number): number {
  if (cards <= 1) return 0;
  if (cards < 20) return 1;
  if (cards < 100) return 2;
  return 3;
}

function PluginShelf({ api }: { api: Api }) {
  const [plugins, setPlugins] = useState<PluginManifest[]>([]);
  useEffect(() => {
    let cancelled = false;
    api.plugins
      .published()
      .then((list) => !cancelled && setPlugins(list))
      .catch(() => undefined);
    return () => {
      cancelled = true;
    };
  }, [api]);
  if (plugins.length === 0) return null;
  return (
    <div className="plugin-shelf">
      <h3 className="small muted">плагіни для карток</h3>
      <ul>
        {plugins.map((p) => (
          <li key={p.id} className="plugin-card">
            <strong>{p.name}</strong>
            <span className="muted small">{p.description}</span>
            <span className="meta">
              <span>{p.author}</span>
              <span>v{p.version}</span>
              <span>{p.placements.map((x) => (x === "inline" ? "у тексті" : "блоком")).join(", ")}</span>
              {p.builtin && <span>вбудований</span>}
            </span>
          </li>
        ))}
      </ul>
    </div>
  );
}
