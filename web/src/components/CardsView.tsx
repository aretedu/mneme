import { useEffect, useState } from "react";
import type { Api, Card, CardInput, Deck, ReviewState } from "../lib/api";
import { formatSeen } from "../lib/review";
import { AnimatePresence, motion } from "motion/react";
import { CardForm, type ImageChange } from "./CardForm";
import { DrumItem, TiltSurface } from "./Drum";
import { DocView } from "./DocView";
import { Icon, Modal } from "./Modal";

const ENTER = { opacity: 0, y: -12, filter: "blur(4px)" };
const SHOWN = { opacity: 1, y: 0, filter: "blur(0px)", transition: { duration: 0.3, ease: "easeOut" as const } };
const LEAVE = { opacity: 0, scale: 0.96, filter: "blur(4px)", transition: { duration: 0.15, ease: "easeOut" as const } };

type Props = {
  api: Api;
  deckId: string;
  decks: Deck[];
  createSignal: number;
  onError: (error: unknown) => void;
};

type Editing = { kind: "new" } | { kind: "edit"; card: Card } | null;

export function CardsView({ api, deckId, decks, createSignal, onError }: Props) {
  const [cards, setCards] = useState<Card[]>([]);
  const [loading, setLoading] = useState(true);
  const [editing, setEditing] = useState<Editing>(null);
  const [confirming, setConfirming] = useState<string | null>(null);
  const [query, setQuery] = useState("");
  const [states, setStates] = useState<Map<string, ReviewState>>(new Map());

  useEffect(() => {
    if (createSignal > 0) setEditing({ kind: "new" });
  }, [createSignal]);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    setConfirming(null);
    setQuery("");
    api.cards
      .list(deckId)
      .then((list) => !cancelled && setCards(list.slice().reverse()))
      .catch((e: unknown) => {
        if (cancelled) return;
        setCards([]);
        onError(e);
      })
      .finally(() => !cancelled && setLoading(false));
    api.review
      .states(deckId)
      .then((list) => !cancelled && setStates(new Map(list.map((st) => [st.cardId, st]))))
      .catch(() => !cancelled && setStates(new Map()));
    return () => {
      cancelled = true;
    };
  }, [api, deckId, onError]);

  const q = query.trim().toLowerCase();
  const visible = q ? cards.filter((c) => c.title.toLowerCase().includes(q) || c.content.toLowerCase().includes(q)) : cards;

  const applyImage = async (cardId: string, image: ImageChange, card: Card): Promise<Card> => {
    if (image.kind === "set") return api.cards.setImage(cardId, image.file);
    if (image.kind === "remove") {
      await api.cards.removeImage(cardId);
      return { ...card, image: null };
    }
    return card;
  };

  const create = async (input: CardInput, image: ImageChange, keepOpen: boolean) => {
    let card = await api.cards.create(input);
    card = await applyImage(card.id, image, card);
    if (card.deckId === deckId) setCards((prev) => [card, ...prev]);
    if (!keepOpen) setEditing(null);
  };

  const update = async (card: Card, input: CardInput, image: ImageChange) => {
    let updated = await api.cards.update(card.id, input);
    updated = await applyImage(card.id, image, updated);
    setCards((prev) => (updated.deckId === deckId ? prev.map((c) => (c.id === updated.id ? updated : c)) : prev.filter((c) => c.id !== updated.id)));
    setEditing(null);
  };

  const restore = async (id: string) => {
    try {
      const state = await api.review.restore(id);
      setStates((prev) => new Map(prev).set(id, state));
    } catch (e) {
      onError(e);
    }
  };

  const retiredCount = [...states.values()].filter((st) => st.retired).length;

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
      <div className="list-head">
        <span className="muted">
          {loading ? "завантаження…" : `${cards.length} ${plural(cards.length)}`}
          {!loading && retiredCount > 0 && ` · вивчено ${retiredCount}`}
        </span>
        {cards.length > 3 && <input className="field search" placeholder="пошук у наборі" value={query} onChange={(e) => setQuery(e.target.value)} />}
      </div>

      {!loading && cards.length === 0 && (
        <div className="empty">
          <p>У наборі поки порожньо.</p>
          <button className="primary" onClick={() => setEditing({ kind: "new" })}>
            <Icon name="plus" size={16} /> створити першу картку
          </button>
        </div>
      )}

      <ul className="drum-list">
        <AnimatePresence initial={false} mode="popLayout">
          {visible.map((card) => (
            <motion.li key={card.id} layout="position" className="drum-row" initial={ENTER} animate={SHOWN} exit={LEAVE}>
              <DrumItem flat>
                <TiltSurface className="card-tile">
                  {card.image && <img className="card-thumb" src={card.image.url} alt="" loading="lazy" />}
                  <div className="card-body">
                    <DocView doc={card.front} className="doc-front" />
                    <DocView doc={card.back} className="doc-back" />
                    <CardReviewLine state={states.get(card.id)} onRestore={() => void restore(card.id)} />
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
                        <button className="link" onClick={() => setEditing({ kind: "edit", card })}>
                          змінити
                        </button>
                        <button className="link" onClick={() => setConfirming(card.id)}>
                          видалити
                        </button>
                      </>
                    )}
                  </div>
                </TiltSurface>
              </DrumItem>
            </motion.li>
          ))}
        </AnimatePresence>
      </ul>

      {editing && (
        <Modal title={editing.kind === "new" ? "Нова картка" : "Зміна картки"} onClose={() => setEditing(null)} wide>
          {editing.kind === "new" ? (
            <CardForm api={api} deckId={deckId} decks={decks} submitLabel="додати" keepOpenLabel="додати й ще одну" onSubmit={create} onCancel={() => setEditing(null)} autoFocus />
          ) : (
            <CardForm
              api={api}
              deckId={editing.card.deckId}
              decks={decks}
              initial={{ front: editing.card.front, back: editing.card.back, image: editing.card.image }}
              submitLabel="зберегти"
              onSubmit={(input, image) => update(editing.card, input, image)}
              onCancel={() => setEditing(null)}
              autoFocus
            />
          )}
        </Modal>
      )}
    </section>
  );
}

function CardReviewLine({ state, onRestore }: { state: ReviewState | undefined; onRestore: () => void }) {
  if (!state || state.new) return null;
  return (
    <div className="card-review">
      {state.retired && <span className="tag retired">вивчена</span>}
      <span className="muted small">{formatSeen(state.reviewedAt)}</span>
      {state.retired && (
        <button className="link small" onClick={onRestore}>
          повернути в повторення
        </button>
      )}
    </div>
  );
}

function plural(n: number): string {
  const mod10 = n % 10;
  const mod100 = n % 100;
  if (mod10 === 1 && mod100 !== 11) return "картка";
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return "картки";
  return "карток";
}
