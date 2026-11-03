import { useCallback, useEffect, useMemo, useState } from "react";
import { createApi, type Card } from "./lib/api";
import { loadUserId, saveUserId } from "./lib/user";
import { CardsView } from "./components/CardsView";
import { ReviewView } from "./components/ReviewView";
import { UserBadge } from "./components/UserBadge";

type View = "cards" | "review";

export function App() {
  const [userId, setUserId] = useState(loadUserId);
  const [view, setView] = useState<View>("cards");
  const [cards, setCards] = useState<Card[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const api = useMemo(() => createApi(() => userId), [userId]);

  const reload = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      setCards(await api.list());
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      setCards([]);
    } finally {
      setLoading(false);
    }
  }, [api]);

  useEffect(() => {
    void reload();
  }, [reload]);

  const changeUser = (id: string) => {
    saveUserId(id);
    setUserId(id);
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
        {view === "cards" ? (
          <CardsView api={api} cards={cards} setCards={setCards} loading={loading} />
        ) : (
          <ReviewView cards={cards} loading={loading} onEmpty={() => setView("cards")} />
        )}
      </main>
    </div>
  );
}
