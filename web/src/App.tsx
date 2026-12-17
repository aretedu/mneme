import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { createApi, type Author, type Deck, type Folder, type User } from "./lib/api";
import { authErrorMessage, withoutAuthError } from "./lib/auth";
import { navigate, useRoute, linkProps } from "./lib/route";
import { AccountMenu } from "./components/AccountMenu";
import { Atmosphere } from "./components/Atmosphere";
import { SignIn } from "./components/SignIn";
import { DeckPreview } from "./components/RegistryView";
import { RegistryPage } from "./components/RegistryPage";
import { LibraryPage } from "./components/LibraryPage";
import { DeckBrowser } from "./components/DeckBrowser";
import { DeckPage } from "./components/DeckPage";
import { HomePage } from "./components/HomePage";
import { AgentsPage } from "./components/AgentsPage";
import { ConnectPage } from "./components/ConnectPage";
import { Segmented } from "./components/Segmented";
import { AssistantPage, ChatDock } from "./components/ChatPanel";
import { ReportsPage } from "./components/ReportsPage";
import { BillingPage } from "./components/BillingPage";
import { FakeCheckoutPage } from "./components/FakeCheckoutPage";
import { AdminPage } from "./components/AdminPage";
import { AdminUserPage } from "./components/AdminUserPage";
import { AdminVisitorPage, AdminVisitorsPage } from "./components/AdminVisitors";
import { usePageViews } from "./lib/visits";

type Session = { state: "loading" } | { state: "signed-out" } | { state: "signed-in"; user: User };

export function App() {
  return <Screens />;
}

function Screens() {
  usePageViews();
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

  if (session.state === "loading")
    return (
      <div className="boot" role="status">
        <span className="boot-mark">mneme</span>
        <span className="spinner" aria-hidden />
        <span className="visually-hidden">завантаження</span>
      </div>
    );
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
    />
  );
}

type WorkspaceProps = {
  api: ReturnType<typeof createApi>;
  user: User;
  onSignOut: () => Promise<void>;
};

type Top = "decks" | "registry" | "library" | "assistant";

function Workspace({ api, user, onSignOut }: WorkspaceProps) {
  const route = useRoute();
  const [decks, setDecks] = useState<Deck[]>([]);
  const [folders, setFolders] = useState<Folder[]>([]);
  const [authors, setAuthors] = useState<Record<string, Author>>({});
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const report = useCallback((e: unknown) => {
    setError(e instanceof Error ? e.message : String(e));
  }, []);

  const reload = useCallback(async () => {
    setError(null);
    try {
      const [deckList, folderList] = await Promise.all([api.decks.list(), api.folders.list()]);
      setDecks(deckList);
      setFolders(folderList);
    } catch (e) {
      report(e);
    } finally {
      setLoading(false);
    }
  }, [api, report]);

  useEffect(() => {
    void reload();
  }, [reload]);

  const originAuthors = useMemo(() => [...new Set(decks.flatMap((d) => (d.origin ? [d.origin.authorId] : [])))].sort().slice(0, 50), [decks]);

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

  const openCopied = useCallback(
    async (deckId: string) => {
      await reload();
      navigate({ page: "deck", deck: deckId, tab: "cards" });
    },
    [reload],
  );

  const updateDeck = (deck: Deck) => setDecks((prev) => prev.map((d) => (d.id === deck.id ? deck : d)));

  const top: Top | null =
    route.page === "registry" ? "registry" : route.page === "library" ? "library" : route.page === "assistant" ? "assistant" : route.page === "decks" || route.page === "deck" ? "decks" : null;
  const deck = route.page === "deck" ? decks.find((d) => d.id === route.deck) : undefined;
  const missing = route.page === "deck" && !loading && !deck ? route.deck : null;
  const retried = useRef<string | null>(null);
  useEffect(() => {
    if (!missing || retried.current === missing) return;
    retried.current = missing;
    void reload();
  }, [missing, reload]);

  const loadShared = useCallback(() => api.registry.shared(route.page === "shared" ? route.token : ""), [api, route]);
  const copyShared = useCallback(() => api.registry.copyShared(route.page === "shared" ? route.token : ""), [api, route]);

  return (
    <div className="shell">
      {route.page !== "connect" && <Atmosphere className="shell-atmo" />}
      <header className="top">
        <a className="brand" {...linkProps({ page: "home" })}>
          mneme
        </a>
        <Segmented
          label="розділи"
          items={[
            { id: "decks", label: "картки" },
            { id: "registry", label: "реєстр" },
            { id: "library", label: "бібліотека" },
            { id: "assistant", label: "асистент" },
          ]}
          active={top}
          onSelect={(next) =>
            navigate(
              next === "decks"
                ? { page: "decks", folder: null }
                : next === "registry"
                  ? { page: "registry", section: "decks", q: "" }
                  : next === "assistant"
                    ? { page: "assistant" }
                    : { page: "library", section: "files" },
            )
          }
        />
        <AccountMenu user={user} onSignOut={onSignOut} />
      </header>

      <main className={route.page === "connect" || route.page === "home" ? "bare" : undefined}>
        {error && route.page !== "home" && (
          <div className="notice" role="alert">
            <span>{error}</span>
            <button className="link" onClick={() => void reload()}>
              ще раз
            </button>
          </div>
        )}

        {route.page === "shared" ? (
          <>
            <a className="link back-link" {...linkProps({ page: "decks", folder: null })}>
              до моїх карток
            </a>
            <DeckPreview load={loadShared} copy={copyShared} onCopied={(id) => void openCopied(id).catch(report)} />
          </>
        ) : route.page === "registry" ? (
          <RegistryPage api={api} section={route.section} query={route.q} onCopied={(id) => void openCopied(id).catch(report)} />
        ) : route.page === "library" ? (
          <LibraryPage api={api} section={route.section} onChanged={() => undefined} />
        ) : route.page === "agents" ? (
          <AgentsPage api={api} />
        ) : route.page === "assistant" ? (
          <AssistantPage api={api} route={route} onChanged={() => void reload()} />
        ) : route.page === "billing" ? (
          <BillingPage api={api} checkout={route.checkout} />
        ) : route.page === "fake-checkout" ? (
          <FakeCheckoutPage api={api} checkout={route.checkout} />
        ) : route.page === "admin" ? (
          <AdminPage api={api} query={route.q} />
        ) : route.page === "admin-user" ? (
          <AdminUserPage key={route.user} api={api} userId={route.user} tab={route.tab} self={user.id} />
        ) : route.page === "admin-visitors" ? (
          <AdminVisitorsPage api={api} kind={route.kind} ip={route.ip} />
        ) : route.page === "admin-visitor" ? (
          <AdminVisitorPage key={route.visitor} api={api} visitorId={route.visitor} />
        ) : route.page === "reports" ? (
          <ReportsPage api={api} selected={route.id} />
        ) : route.page === "connect" ? (
          <ConnectPage api={api} request={route.request} error={route.error} />
        ) : route.page === "home" ? (
          <HomePage api={api} user={user} decks={decks} loading={loading} error={error} onRetry={() => void reload()} />
        ) : loading ? (
          <p className="empty">завантаження…</p>
        ) : route.page === "deck" ? (
          deck ? (
            <DeckPage
              key={deck.id}
              api={api}
              deck={deck}
              decks={decks}
              folders={folders}
              tab={route.tab}
              originAuthor={deck.origin ? (authors[deck.origin.authorId] ?? null) : null}
              onChanged={reload}
              onDeckChange={updateDeck}
              onError={report}
            />
          ) : (
            <div className="empty">
              <p>Такого набору немає.</p>
              <a className="link" {...linkProps({ page: "decks", folder: null })}>
                до карток
              </a>
            </div>
          )
        ) : (
          <DeckBrowser api={api} folders={folders} decks={decks} folderId={route.folder && folders.some((f) => f.id === route.folder) ? route.folder : null} onChanged={reload} />
        )}
      </main>
      <ChatDock api={api} route={route} onChanged={() => void reload()} />
    </div>
  );
}
