import { useCallback, useEffect, useMemo, useState } from "react";
import { createApi, type Deck } from "./lib/api";
import { loadSelectedDeck, pickDeck, saveSelectedDeck } from "./lib/decks";
import { loadUserId, saveUserId } from "./lib/user";
import { CardsView } from "./components/CardsView";
import { DeckBar } from "./components/DeckBar";
import { ReviewView } from "./components/ReviewView";
import { StatsView } from "./components/StatsView";
import { UserBadge } from "./components/UserBadge";

type View = "cards" | "review" | "stats";

export function App() {
  const [userId, setUserId] = useState(loadUserId);
  const [view, setView] = useState<View>("cards");
  const [decks, setDecks] = useState<Deck[]>([]);
  const [deckId, setDeckId] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const api = useMemo(() => createApi(() => userId), [userId]);

  const report = useCallback((e: unknown) => {
    setError(e instanceof Error ? e.message : String(e));
  }, []);

  const select = useCallback(
    (id: string | null) => {
      setDeckId(id);
      saveSelectedDeck(userId, id);
    },
    [userId],
  );

  const reload = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const list = await api.decks.list();
      setDecks(list);
      select(pickDeck(list, loadSelectedDeck(userId)));
    } catch (e) {
      report(e);
      setDecks([]);
      setDeckId(null);
    } finally {
      setLoading(false);
    }
  }, [api, report, select, userId]);

  useEffect(() => {
    void reload();
  }, [reload]);

  const changeUser = (id: string) => {
    saveUserId(id);
    setUserId(id);
  };

  const createDeck = async (name: string) => {
    const deck = await api.decks.create({ name, description: "" });
    setDecks((prev) => [...prev, deck]);
    select(deck.id);
    setView("cards");
  };

  const renameDeck = async (deck: Deck, name: string) => {
    const updated = await api.decks.update(deck.id, { name, description: deck.description });
    setDecks((prev) => prev.map((d) => (d.id === updated.id ? updated : d)));
  };

  const deleteDeck = async (deck: Deck) => {
    try {
      await api.decks.remove(deck.id);
      const rest = decks.filter((d) => d.id !== deck.id);
      setDecks(rest);
      select(pickDeck(rest, null));
    } catch (e) {
      report(e);
    }
  };

  return (
    <div className="shell">
      <header className="top">
        <span className="brand">mneme</span>
        <nav className="tabs">
          <button className={view === "cards" ? "tab active" : "tab"} onClick={() => setView("cards")}>
            картки
          </button>
          <button className={view === "review" ? "tab active" : "tab"} onClick={() => setView("review")}>
            повторення
          </button>
          <button className={view === "stats" ? "tab active" : "tab"} onClick={() => setView("stats")}>
            статистика
          </button>
        </nav>
        <UserBadge userId={userId} onChange={changeUser} />
      </header>

      <main>
        {error && (
          <div className="notice" role="alert">
            <span>{error}</span>
            <button className="link" onClick={() => void reload()}>
              ще раз
            </button>
          </div>
        )}

        {loading ? (
          <p className="empty">завантаження…</p>
        ) : (
          <>
            <DeckBar
              decks={decks}
              selected={deckId}
              onSelect={select}
              onCreate={createDeck}
              onRename={renameDeck}
              onDelete={deleteDeck}
            />
            {!deckId ? (
              <p className="empty">Створіть першу колоду, щоб додавати картки.</p>
            ) : view === "cards" ? (
              <CardsView api={api} deckId={deckId} decks={decks} onError={report} />
            ) : view === "review" ? (
              <ReviewView api={api} deckId={deckId} onError={report} onEmpty={() => setView("cards")} />
            ) : (
              <StatsView
                api={api}
                deckId={deckId}
                deckName={decks.find((d) => d.id === deckId)?.name ?? ""}
                onError={report}
              />
            )}
          </>
        )}
      </main>
    </div>
  );
}
