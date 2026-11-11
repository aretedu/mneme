import { useEffect, useState } from "react";
import type { Api, Card, Deck } from "../lib/api";
import { CardForm } from "./CardForm";

type Props = {
  api: Api;
  deckId: string;
  decks: Deck[];
  onError: (error: unknown) => void;
};

export function CardsView({ api, deckId, decks, onError }: Props) {
  const [cards, setCards] = useState<Card[]>([]);
  const [loading, setLoading] = useState(true);
  const [editing, setEditing] = useState<string | null>(null);
  const [confirming, setConfirming] = useState<string | null>(null);
  const [query, setQuery] = useState("");

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    setEditing(null);
    setConfirming(null);
    setQuery("");
    api.cards
      .list(deckId)
      .then((list) => {
        if (!cancelled) setCards(list.slice().reverse());
      })
      .catch((e: unknown) => {
        if (cancelled) return;
        setCards([]);
        onError(e);
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [api, deckId, onError]);

  const q = query.trim().toLowerCase();
  const visible = q
    ? cards.filter((c) => c.title.toLowerCase().includes(q) || c.content.toLowerCase().includes(q))
    : cards;

  const remove = async (id: string) => {
    setConfirming(null);
    try {
      await api.cards.remove(id);
      setCards((prev) => prev.filter((c) => c.id !== id));
    } catch (e) {
      onError(e);
    }
  };

  return (
    <section className="stack">
      <CardForm
        key={deckId}
        deckId={deckId}
        submitLabel="додати"
        onSubmit={async (input) => {
          const card = await api.cards.create(input);
          setCards((prev) => [card, ...prev]);
        }}
      />

      <div className="list-head">
        <span className="muted">
          {loading ? "завантаження…" : `${cards.length} ${plural(cards.length)}`}
        </span>
        {cards.length > 3 && (
          <input
            className="field search"
            placeholder="пошук"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
          />
        )}
      </div>

      {!loading && cards.length === 0 && (
        <p className="empty">У колоді поки порожньо. Додайте першу картку вище.</p>
      )}

      <ul className="cards">
        {visible.map((card) =>
          editing === card.id ? (
            <li key={card.id} className="card editing">
              <CardForm
                deckId={card.deckId}
                decks={decks}
                initial={{ title: card.title, content: card.content }}
                submitLabel="зберегти"
                autoFocus
                onCancel={() => setEditing(null)}
                onSubmit={async (input) => {
                  const updated = await api.cards.update(card.id, input);
                  setCards((prev) =>
                    updated.deckId === deckId
                      ? prev.map((c) => (c.id === updated.id ? updated : c))
                      : prev.filter((c) => c.id !== updated.id),
                  );
                  setEditing(null);
                }}
              />
            </li>
          ) : (
            <li key={card.id} className="card">
              <div className="card-body">
                <h3>{card.title}</h3>
                <p>{card.content}</p>
              </div>
              <div className="card-actions">
                {confirming === card.id ? (
                  <>
                    <button className="link danger" onClick={() => void remove(card.id)}>
                      видалити?
                    </button>
                    <button className="link" onClick={() => setConfirming(null)}>
                      ні
                    </button>
                  </>
                ) : (
                  <>
                    <button className="link" onClick={() => setEditing(card.id)}>
                      змінити
                    </button>
                    <button className="link" onClick={() => setConfirming(card.id)}>
                      видалити
                    </button>
                  </>
                )}
              </div>
            </li>
          ),
        )}
      </ul>
    </section>
  );
}

function plural(n: number): string {
  const mod10 = n % 10;
  const mod100 = n % 100;
  if (mod10 === 1 && mod100 !== 11) return "картка";
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return "картки";
  return "карток";
}
