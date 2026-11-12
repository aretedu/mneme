import { useCallback, useEffect, useMemo, useState } from "react";
import { createApi, type Author, type Deck, type User } from "./lib/api";
import { authErrorMessage, withoutAuthError } from "./lib/auth";
import { loadSelectedDeck, pickDeck, saveSelectedDeck } from "./lib/decks";
import { AccountMenu } from "./components/AccountMenu";
import { SignIn } from "./components/SignIn";
import { CardsView } from "./components/CardsView";
import { DeckBar } from "./components/DeckBar";
import { ReviewView } from "./components/ReviewView";
import { StatsView } from "./components/StatsView";
import { DeckPreview, LibraryView } from "./components/LibraryView";
import { sharedToken } from "./lib/files";
import { GridBackground } from "./components/GridBackground";

type View = "cards" | "review" | "stats" | "library";

type Session = { state: "loading" } | { state: "signed-out" } | { state: "signed-in"; user: User };

export function App() {
  return (
    <>
      <GridBackground />
      <Screens />
    </>
  );
}

function Screens() {
  const [session, setSession] = useState<Session>({ state: "loading" });
  const [authError] = useState(() => authErrorMessage(window.location.search));
  const api = useMemo(() => createApi(() => setSession({ state: "signed-out" })), []);

  useEffect(() => {
    if (authError) window.history.replaceState(null, "", withoutAuthError(window.location.href));
  }, [authError]);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const status = await api.auth.status();
        if (!status.authenticated) {
          if (!cancelled) setSession({ state: "signed-out" });
          return;
        }
        const user = await api.users.me();
        if (!cancelled) setSession({ state: "signed-in", user });
      } catch {
        if (!cancelled) setSession({ state: "signed-out" });
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [api]);

  if (session.state === "loading") return <p className="empty">завантаження…</p>;
  if (session.state === "signed-out") return <SignIn error={authError} />;

  return (
    <Workspace
      key={session.user.id}
      api={api}
      user={session.user}
      onSignOut={async () => {
        await api.auth.logout();
        setSession({ state: "signed-out" });
      }}
      onDelete={async () => {
        await api.users.remove();
        await api.auth.logout().catch(() => undefined);
        setSession({ state: "signed-out" });
      }}
    />
  );
}

type WorkspaceProps = {
  api: ReturnType<typeof createApi>;
  user: User;
  onSignOut: () => Promise<void>;
  onDelete: () => Promise<void>;
};

function Workspace({ api, user, onSignOut, onDelete }: WorkspaceProps) {
  const userId = user.id;
  const [view, setView] = useState<View>("cards");
  const [token, setToken] = useState(() => sharedToken(window.location.pathname));
  const [cardsVersion, setCardsVersion] = useState(0);
  const [authors, setAuthors] = useState<Record<string, Author>>({});
  const [decks, setDecks] = useState<Deck[]>([]);
  const [deckId, setDeckId] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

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

  const originAuthors = useMemo(
    () => [...new Set(decks.flatMap((d) => (d.origin ? [d.origin.authorId] : [])))].sort().slice(0, 50),
    [decks],
  );

  useEffect(() => {
    if (originAuthors.length === 0) return;
    let cancelled = false;
    api.registry
      .authors(originAuthors)
      .then((list) => !cancelled && setAuthors(Object.fromEntries(list.map((a) => [a.id, a]))))
      .catch(() => undefined);
    return () => {
      cancelled = true;
    };
  }, [api, originAuthors]);

  const openDeck = useCallback(
    async (id: string) => {
      const list = await api.decks.list();
      setDecks(list);
      select(id);
      setCardsVersion((v) => v + 1);
      setView("cards");
    },
    [api, select],
  );

  const leaveShared = () => {
    setToken(null);
    window.history.replaceState(null, "", "/");
  };

  const updateDeck = (deck: Deck) => setDecks((prev) => prev.map((d) => (d.id === deck.id ? deck : d)));

  const loadShared = useCallback(() => api.registry.shared(token ?? ""), [api, token]);
  const copyShared = useCallback(() => api.registry.copyShared(token ?? ""), [api, token]);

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
          <button className={view === "library" ? "tab active" : "tab"} onClick={() => setView("library")}>
            бібліотека
          </button>
        </nav>
        <AccountMenu user={user} onSignOut={onSignOut} onDelete={onDelete} />
      </header>

      <main className={!token && view !== "library" && !loading ? "with-decks" : undefined}>
        {error && (
          <div className="notice" role="alert">
            <span>{error}</span>
            <button className="link" onClick={() => void reload()}>
              ще раз
            </button>
          </div>
        )}

        {token ? (
          <>
            <button className="link back" onClick={leaveShared}>
              до моїх колод
            </button>
            <DeckPreview
              load={loadShared}
              copy={copyShared}
              onCopied={(id) => {
                leaveShared();
                void openDeck(id);
              }}
            />
          </>
        ) : view === "library" ? (
          <LibraryView api={api} onCopied={(id) => void openDeck(id).catch(report)} />
        ) : loading ? (
          <p className="empty">завантаження…</p>
        ) : (
          <>
            <DeckBar
              api={api}
              originAuthor={(() => {
                const origin = decks.find((d) => d.id === deckId)?.origin;
                return origin ? (authors[origin.authorId] ?? null) : null;
              })()}
              onDeckChange={updateDeck}
              onImported={(id) => void openDeck(id).catch(report)}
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
              <CardsView key={`${deckId}:${cardsVersion}`} api={api} deckId={deckId} decks={decks} onError={report} />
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
