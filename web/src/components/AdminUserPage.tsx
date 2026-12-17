import { useCallback, useEffect, useState, type ReactNode } from "react";
import type { Api } from "../lib/api";
import { initials } from "../lib/auth";
import { linkProps } from "../lib/route";
import {
  ADMIN_TABS,
  ACTION_LABELS,
  SERVICE_LABELS,
  TAB_LABELS,
  actorLabel,
  dataSummary,
  eventLabel,
  folderPath,
  formatBytes,
  formatCount,
  formatMicros,
  formatMoney,
  formatTime,
  num,
  parseData,
  parseDoc,
  percentOf,
  primaryEmail,
  short,
  type AdminAction,
  type AdminTab,
  type AuditEvent,
  type Overview,
} from "../lib/admin";
import { DocView } from "./DocView";
import { AdminActionButton } from "./AdminAction";
import { AccountTags, Unavailable } from "./AdminPage";
import { UserVisitsTab } from "./AdminVisitors";
import "../admin.css";

type Props = { api: Api; userId: string; tab: AdminTab; self: string };

function useLoad<T>(load: () => Promise<T>) {
  const [data, setData] = useState<T | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [version, setVersion] = useState(0);
  useEffect(() => {
    let cancelled = false;
    setError(null);
    load()
      .then((d) => !cancelled && setData(d))
      .catch((e: unknown) => !cancelled && setError(e instanceof Error ? e.message : String(e)));
    return () => {
      cancelled = true;
    };
  }, [load, version]);
  const reload = useCallback(() => setVersion((v) => v + 1), []);
  return { data, error, reload };
}

function Loading({ error }: { error: string | null }) {
  return error ? <p className="form-error">{error}</p> : <p className="empty">завантаження…</p>;
}

function Panel({ title, children, actions }: { title: string; children: ReactNode; actions?: ReactNode }) {
  return (
    <div className="panel">
      <div className="admin-row">
        <h2 className="admin-subtitle">{title}</h2>
        {actions && <span className="admin-row">{actions}</span>}
      </div>
      {children}
    </div>
  );
}

function Bar({ percent }: { percent: number }) {
  return (
    <div className={percent >= 100 ? "admin-bar full" : "admin-bar"} role="meter" aria-valuenow={percent} aria-valuemin={0} aria-valuemax={100}>
      <span style={{ width: `${percent}%` }} />
    </div>
  );
}

export function AdminUserPage({ api, userId, tab, self }: Props) {
  const loadOverview = useCallback(() => api.admin.overview(userId), [api, userId]);
  const overview = useLoad<Overview>(loadOverview);
  const account = overview.data?.account ?? null;
  const act = (action: AdminAction, extra: Partial<Parameters<typeof AdminActionButton>[0]> = {}) => (
    <AdminActionButton api={api} userId={userId} action={action} onDone={overview.reload} {...extra} />
  );

  return (
    <section className="stack admin-page">
      <a className="link back-link" {...linkProps({ page: "admin", q: "" })}>
        до списку
      </a>
      <div className="admin-head">
        {account?.avatarUrl ? (
          <img className="avatar" src={account.avatarUrl} alt="" referrerPolicy="no-referrer" />
        ) : (
          <span className="avatar">{initials(account?.displayName ?? "?")}</span>
        )}
        <div>
          <h1 className="section-title">{account ? account.displayName || "без імені" : "…"}</h1>
          <p className="meta">
            <span>{account ? primaryEmail(account) : ""}</span>
            <span className="admin-mono">{userId}</span>
            {overview.data?.billing && <span>план {overview.data.billing.plan}</span>}
          </p>
        </div>
        {account && (account.role === "admin" || account.blockedAt) && <AccountTags account={account} />}
      </div>
      <nav className="admin-tabs" aria-label="розділи користувача">
        {ADMIN_TABS.map((t) => (
          <a key={t} className={t === tab ? "chip active" : "chip"} aria-current={t === tab ? "page" : undefined} {...linkProps({ page: "admin-user", user: userId, tab: t })}>
            {TAB_LABELS[t]}
          </a>
        ))}
      </nav>
      {tab === "overview" ? (
        overview.data ? (
          <OverviewTab data={overview.data} act={act} userId={userId} self={self} />
        ) : (
          <Loading error={overview.error} />
        )
      ) : tab === "tokens" ? (
        <TokensTab api={api} userId={userId} onChanged={overview.reload} />
      ) : tab === "events" ? (
        <EventsTab api={api} userId={userId} />
      ) : tab === "visits" ? (
        <UserVisitsTab api={api} userId={userId} />
      ) : tab === "library" ? (
        <LibraryTab api={api} userId={userId} onChanged={overview.reload} />
      ) : tab === "files" ? (
        <FilesTab api={api} userId={userId} onChanged={overview.reload} />
      ) : tab === "billing" ? (
        <BillingTab api={api} userId={userId} onChanged={overview.reload} />
      ) : tab === "chat" ? (
        <ChatTab api={api} userId={userId} />
      ) : (
        <JournalTab api={api} userId={userId} />
      )}
    </section>
  );
}

type Act = (action: AdminAction, extra?: Partial<Parameters<typeof AdminActionButton>[0]>) => ReactNode;

function OverviewTab({ data, act, userId, self }: { data: Overview; act: Act; userId: string; self: string }) {
  const { account, library, storage, billing, ai } = data;
  const daily = library?.dailyReviews ?? [];
  const peak = Math.max(1, ...daily.map((d) => num(d.count)));
  return (
    <>
      {data.unavailable.length > 0 && <Unavailable services={data.unavailable} />}
      <div className="admin-grid">
        {account && (
          <Panel
            title="Акаунт"
            actions={
              userId !== self && (
                <>
                  {account.blockedAt
                    ? act("unblock")
                    : act("block", { danger: true, description: "Усі сесії й агентські токени буде відкликано, увійти знову не вийде." })}
                  {act("delete_account", { danger: true, fields: ["confirm"], description: "Видалить усі дані користувача в усіх сервісах. Скасувати неможливо." })}
                </>
              )
            }
          >
            <dl className="admin-facts">
              <dt>роль</dt>
              <dd>{account.role}</dd>
              <dt>створений</dt>
              <dd>{formatTime(account.createdAt)}</dd>
              <dt>востаннє</dt>
              <dd>{formatTime(account.lastSeenAt)}</dd>
              <dt>сесій</dt>
              <dd>{account.activeSessions}</dd>
              <dt>агентських токенів</dt>
              <dd>{account.agentTokens}</dd>
              {account.blockedAt && (
                <>
                  <dt>заблокований</dt>
                  <dd>
                    {formatTime(account.blockedAt)}: {account.blockedReason}
                  </dd>
                </>
              )}
              {account.identities.map((i) => (
                <IdentityFacts key={i.provider + i.subject} provider={i.provider} email={i.email} last={i.lastSignInAt} />
              ))}
            </dl>
          </Panel>
        )}
        {library && (
          <Panel title="Набори">
            <dl className="admin-facts">
              <dt>папок / наборів / карток</dt>
              <dd>
                {formatCount(library.folders)} / {formatCount(library.decks)} / {formatCount(library.cards)}
              </dd>
              <dt>публічних / за посиланням</dt>
              <dd>
                {formatCount(library.publicDecks)} / {formatCount(library.sharedDecks)}
              </dd>
              <dt>повторень усього</dt>
              <dd>{formatCount(library.reviewsTotal)}</dd>
              <dt>останнє повторення</dt>
              <dd>{formatTime(library.lastReviewAt)}</dd>
              <dt>плагіни</dt>
              <dd>{library.installedPlugins.join(", ") || "—"}</dd>
            </dl>
            {daily.length > 0 && (
              <div className="admin-spark" title="повторення за 30 днів">
                {daily.map((d) => (
                  <span key={d.day} title={`${d.day}: ${num(d.count)}`} style={{ height: `${Math.max(4, (num(d.count) * 100) / peak)}%` }} />
                ))}
              </div>
            )}
          </Panel>
        )}
        {storage && (
          <Panel title="Сховище">
            <p>
              {formatBytes(storage.usedBytes)} з {formatBytes(storage.quotaBytes)} · {formatCount(storage.fileCount)} файлів
              {storage.hasOverride && <span className="admin-tag">своя квота</span>}
            </p>
            <Bar percent={percentOf(storage.usedBytes, storage.quotaBytes)} />
          </Panel>
        )}
        {billing && (
          <Panel title="Оплата">
            <dl className="admin-facts">
              <dt>план</dt>
              <dd>{billing.plan}</dd>
              <dt>підписка</dt>
              <dd>{billing.subscription ? `${billing.subscription.status}, до ${formatTime(billing.subscription.periodEnd)}${billing.subscription.cancelAtPeriodEnd ? ", не продовжиться" : ""}` : "немає"}</dd>
              <dt>картка</dt>
              <dd>{billing.paymentMethod || "—"}</dd>
            </dl>
          </Panel>
        )}
        {ai && (
          <Panel title="ШІ">
            <p>
              сьогодні {formatMicros(ai.todayMicros)} з {formatMicros(ai.dailyLimitMicros)}
            </p>
            <Bar percent={percentOf(ai.todayMicros, ai.dailyLimitMicros)} />
            <p className="muted small">
              за 30 днів: {formatCount(ai.inputTokens30d)} вхідних і {formatCount(ai.outputTokens30d)} вихідних токенів
            </p>
          </Panel>
        )}
      </div>
    </>
  );
}

function IdentityFacts({ provider, email, last }: { provider: string; email: string; last: string | null }) {
  return (
    <>
      <dt>{provider}</dt>
      <dd>
        {email} · вхід {formatTime(last)}
      </dd>
    </>
  );
}

function TokensTab({ api, userId, onChanged }: { api: Api; userId: string; onChanged: () => void }) {
  const loadTokens = useCallback(() => api.admin.tokens(userId), [api, userId]);
  const loadAi = useCallback(() => api.admin.ai(userId), [api, userId]);
  const tokens = useLoad(loadTokens);
  const ai = useLoad(loadAi);
  const sessions = tokens.data?.sessions?.sessions ?? [];
  const agentTokens = tokens.data?.agentTokens?.tokens ?? [];
  const days = ai.data?.usage?.days ?? [];
  const calls = ai.data?.calls?.calls ?? [];
  const btn = (action: AdminAction, extra: Partial<Parameters<typeof AdminActionButton>[0]>, reload: () => void) => (
    <AdminActionButton api={api} userId={userId} action={action} onDone={() => {
      reload();
      onChanged();
    }} {...extra} />
  );
  return (
    <>
      {[...(tokens.data?.unavailable ?? []), ...(ai.data?.unavailable ?? [])].length > 0 && (
        <Unavailable services={[...new Set([...(tokens.data?.unavailable ?? []), ...(ai.data?.unavailable ?? [])])]} />
      )}
      <Panel title="Сесії" actions={sessions.length > 0 && btn("revoke_sessions", { danger: true }, tokens.reload)}>
        {!tokens.data ? (
          <Loading error={tokens.error} />
        ) : sessions.length === 0 ? (
          <p className="muted">Активних сесій немає.</p>
        ) : (
          <div className="admin-scroll">
            <table className="admin-table">
              <thead>
                <tr>
                  <th>id</th>
                  <th>створена</th>
                  <th>востаннє</th>
                  <th>спливає</th>
                  <th />
                </tr>
              </thead>
              <tbody>
                {sessions.map((s) => (
                  <tr key={s.id}>
                    <td className="admin-mono">{s.id}</td>
                    <td>{formatTime(s.createdAt)}</td>
                    <td>{formatTime(s.lastSeenAt)}</td>
                    <td>{formatTime(s.expiresAt)}</td>
                    <td className="actions">{btn("revoke_session", { input: { sessionId: s.id }, label: "завершити" }, tokens.reload)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Panel>
      <Panel title="Агентські токени">
        {!tokens.data ? (
          <Loading error={tokens.error} />
        ) : agentTokens.length === 0 ? (
          <p className="muted">Токенів немає.</p>
        ) : (
          <div className="admin-scroll">
            <table className="admin-table">
              <thead>
                <tr>
                  <th>назва</th>
                  <th>тип</th>
                  <th>доступ</th>
                  <th>створений</th>
                  <th>востаннє</th>
                  <th>спливає</th>
                  <th />
                </tr>
              </thead>
              <tbody>
                {agentTokens.map((t) => (
                  <tr key={t.id}>
                    <td>
                      {t.name || t.clientName || t.clientId} <span className="admin-mono muted">{t.prefix}</span>
                    </td>
                    <td>{t.kind === "oauth" ? `OAuth ${t.clientName}` : "особистий"}</td>
                    <td>{t.scope === "write" ? "читання й запис" : "читання"}</td>
                    <td>{formatTime(t.createdAt)}</td>
                    <td>{formatTime(t.lastUsedAt)}</td>
                    <td>{formatTime(t.refreshExpiresAt ?? t.accessExpiresAt)}</td>
                    <td className="actions">{btn("revoke_token", { input: { tokenId: t.id }, label: "відкликати", danger: true }, tokens.reload)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Panel>
      <Panel title="ШІ: витрати за днями" actions={btn("reset_ai_budget", { description: "Сьогоднішні витрати забудуться, ліміт почнеться з нуля." }, ai.reload)}>
        {!ai.data ? (
          <Loading error={ai.error} />
        ) : days.length === 0 ? (
          <p className="muted">За 30 днів ШІ не використовувався.</p>
        ) : (
          <table className="admin-table">
            <thead>
              <tr>
                <th>день</th>
                <th className="num">витрачено</th>
                <th className="num">% ліміту</th>
              </tr>
            </thead>
            <tbody>
              {days.map((d) => (
                <tr key={d.day}>
                  <td>{d.day}</td>
                  <td className="num">{formatMicros(d.spentMicros)}</td>
                  <td className="num">{percentOf(d.spentMicros, ai.data?.usage?.dailyLimitMicros ?? 0)}%</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </Panel>
      <Panel title="ШІ: виклики моделей">
        {!ai.data ? (
          <Loading error={ai.error} />
        ) : calls.length === 0 ? (
          <p className="muted">Викликів немає.</p>
        ) : (
          <div className="admin-scroll">
            <table className="admin-table">
              <thead>
                <tr>
                  <th>час</th>
                  <th>модель</th>
                  <th>де</th>
                  <th className="num">вхід</th>
                  <th className="num">вихід</th>
                  <th className="num">вартість</th>
                </tr>
              </thead>
              <tbody>
                {calls.map((c) => (
                  <tr key={c.id}>
                    <td>{formatTime(c.at)}</td>
                    <td>{c.model}</td>
                    <td>{c.feature}</td>
                    <td className="num">{formatCount(c.inputTokens)}</td>
                    <td className="num">{formatCount(c.outputTokens)}</td>
                    <td className="num">{formatMicros(c.micros)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Panel>
    </>
  );
}

function EventsTab({ api, userId }: { api: Api; userId: string }) {
  const [service, setService] = useState("");
  const [events, setEvents] = useState<AuditEvent[] | null>(null);
  const [next, setNext] = useState<{ before: string; beforeId: string } | null>(null);
  const [unavailable, setUnavailable] = useState<string[]>([]);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(
    async (cursor: { before: string; beforeId: string } | null) => {
      setError(null);
      try {
        const page = await api.admin.events(userId, { service, ...(cursor ?? {}) });
        setEvents((list) => (cursor ? [...(list ?? []), ...page.events] : page.events));
        setNext(page.next);
        setUnavailable(page.unavailable);
      } catch (e) {
        setError(e instanceof Error ? e.message : String(e));
      }
    },
    [api, userId, service],
  );

  useEffect(() => {
    setEvents(null);
    void load(null);
  }, [load]);

  return (
    <>
      <div className="admin-row" role="radiogroup" aria-label="сервіс">
        {["", ...Object.keys(SERVICE_LABELS)].map((s) => (
          <button key={s || "all"} role="radio" aria-checked={service === s} className={service === s ? "chip active" : "chip"} onClick={() => setService(s)}>
            {s ? SERVICE_LABELS[s] : "усі"}
          </button>
        ))}
      </div>
      {unavailable.length > 0 && <Unavailable services={unavailable} />}
      {events === null ? (
        <Loading error={error} />
      ) : events.length === 0 ? (
        <p className="empty">Подій немає.</p>
      ) : (
        <div className="admin-scroll">
          <table className="admin-table">
            <thead>
              <tr>
                <th>час</th>
                <th>сервіс</th>
                <th>подія</th>
                <th>хто</th>
                <th>деталі</th>
              </tr>
            </thead>
            <tbody>
              {events.map((e) => (
                <tr key={`${e.service}-${e.id}`}>
                  <td>{formatTime(e.at)}</td>
                  <td>{SERVICE_LABELS[e.service] ?? e.service}</td>
                  <td>{eventLabel(e.kind)}</td>
                  <td>{actorLabel(e.actorType, e.actorId, userId)}</td>
                  <td className="small">
                    {e.subjectType && (
                      <span className="muted">
                        {e.subjectType} {short(e.subjectId)}{" "}
                      </span>
                    )}
                    {dataSummary(parseData(e.dataJson))}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {error && events && <p className="form-error">{error}</p>}
      {next && (
        <button className="link" onClick={() => void load(next)}>
          ще
        </button>
      )}
    </>
  );
}

const VISIBILITY: Record<string, string> = { private: "приватний", shared: "за посиланням", public: "у реєстрі" };

function LibraryTab({ api, userId, onChanged }: { api: Api; userId: string; onChanged: () => void }) {
  const loadLibrary = useCallback(() => api.admin.library(userId), [api, userId]);
  const loadReviews = useCallback(() => api.admin.reviews(userId), [api, userId]);
  const library = useLoad(loadLibrary);
  const reviews = useLoad(loadReviews);
  const [open, setOpen] = useState<string | null>(null);
  const decks = library.data?.decks?.decks ?? [];
  const folders = library.data?.folders?.folders ?? [];
  const entries = reviews.data?.reviews?.entries ?? [];
  return (
    <>
      {library.data && library.data.unavailable.length > 0 && <Unavailable services={library.data.unavailable} />}
      <Panel title="Набори">
        {!library.data ? (
          <Loading error={library.error} />
        ) : decks.length === 0 ? (
          <p className="muted">Наборів немає.</p>
        ) : (
          <div className="admin-scroll">
            <table className="admin-table">
              <thead>
                <tr>
                  <th>назва</th>
                  <th>папка</th>
                  <th>видимість</th>
                  <th className="num">картки</th>
                  <th>алгоритм</th>
                  <th>змінено</th>
                  <th />
                </tr>
              </thead>
              <tbody>
                {decks.map((d) => (
                  <tr key={d.id}>
                    <td>
                      <button className="link" aria-expanded={open === d.id} onClick={() => setOpen(open === d.id ? null : d.id)}>
                        {d.name}
                      </button>
                      {d.aiLocked && <span className="admin-tag">без ШІ</span>}
                    </td>
                    <td>{d.folderId ? folderPath(folders, d.folderId) : "—"}</td>
                    <td>{VISIBILITY[d.visibility] ?? d.visibility}</td>
                    <td className="num">{formatCount(d.cards)}</td>
                    <td>{d.algorithm}</td>
                    <td>{formatTime(d.updatedAt)}</td>
                    <td className="actions">
                      {d.visibility !== "private" && (
                        <AdminActionButton api={api} userId={userId} action="unpublish_deck" input={{ deckId: d.id }} label="приховати" onDone={() => {
                          library.reload();
                          onChanged();
                        }} />
                      )}
                      <AdminActionButton api={api} userId={userId} action="delete_deck" input={{ deckId: d.id }} label="видалити" danger onDone={() => {
                        library.reload();
                        onChanged();
                      }} />
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Panel>
      {open && <DeckCards api={api} userId={userId} deckId={open} />}
      <Panel title="Останні повторення">
        {!reviews.data ? (
          <Loading error={reviews.error} />
        ) : entries.length === 0 ? (
          <p className="muted">Повторень немає.</p>
        ) : (
          <table className="admin-table">
            <thead>
              <tr>
                <th>час</th>
                <th>картка</th>
                <th className="num">оцінка</th>
                <th className="num">інтервал, днів</th>
                <th>алгоритм</th>
              </tr>
            </thead>
            <tbody>
              {entries.map((e) => (
                <tr key={e.id}>
                  <td>{formatTime(e.reviewedAt)}</td>
                  <td className="admin-mono">
                    {short(e.cardId)}
                    {e.wasNew && <span className="admin-tag">нова</span>}
                  </td>
                  <td className="num">{e.grade}</td>
                  <td className="num">{e.intervalDays}</td>
                  <td>{e.algorithm}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </Panel>
    </>
  );
}

function DeckCards({ api, userId, deckId }: { api: Api; userId: string; deckId: string }) {
  const loadDeck = useCallback(() => api.admin.deck(userId, deckId), [api, userId, deckId]);
  const { data, error } = useLoad(loadDeck);
  const deck = data?.deck?.deck;
  const cards = data?.deck?.cards ?? [];
  return (
    <Panel title={deck ? `${deck.name} · карток: ${cards.length}` : "Картки"}>
      {!data ? (
        <Loading error={error} />
      ) : cards.length === 0 ? (
        <p className="muted">Карток немає.</p>
      ) : (
        <div className="admin-cards">
          {cards.map((c) => (
            <div key={c.id} className="panel admin-card">
              <DocView doc={parseDoc(c.frontJson)} className="doc-front" />
              <DocView doc={parseDoc(c.backJson)} className="doc-back" />
              <p className="meta">
                {c.imageFileId && <span>з фото</span>}
                {c.review ? (
                  <>
                    <span>повторень {c.review.reviews}</span>
                    <span>помилок {c.review.lapses}</span>
                    <span>наступне {formatTime(c.review.dueAt)}</span>
                    {c.review.retiredAt && <span>вивчена</span>}
                  </>
                ) : (
                  <span>нова</span>
                )}
              </p>
            </div>
          ))}
        </div>
      )}
    </Panel>
  );
}

function FilesTab({ api, userId, onChanged }: { api: Api; userId: string; onChanged: () => void }) {
  const loadFiles = useCallback(() => api.admin.files(userId), [api, userId]);
  const { data, error, reload } = useLoad(loadFiles);
  const refresh = () => {
    reload();
    onChanged();
  };
  const storage = data?.storage;
  const files = data?.files?.files ?? [];
  return (
    <>
      {data && data.unavailable.length > 0 && <Unavailable services={data.unavailable} />}
      <Panel title="Сховище" actions={<AdminActionButton api={api} userId={userId} action="set_quota" fields={["quota"]} onDone={refresh} />}>
        {!data ? (
          <Loading error={error} />
        ) : storage ? (
          <>
            <p>
              {formatBytes(storage.usedBytes)} з {formatBytes(storage.quotaBytes)} · {formatCount(storage.fileCount)} файлів
              {storage.hasOverride && <span className="admin-tag">своя квота {formatBytes(storage.overrideBytes)}</span>}
            </p>
            <Bar percent={percentOf(storage.usedBytes, storage.quotaBytes)} />
          </>
        ) : null}
      </Panel>
      <Panel title="Файли">
        {!data ? (
          <Loading error={error} />
        ) : files.length === 0 ? (
          <p className="muted">Файлів немає.</p>
        ) : (
          <div className="admin-scroll">
            <table className="admin-table">
              <thead>
                <tr>
                  <th>назва</th>
                  <th>сервіс</th>
                  <th>тип</th>
                  <th className="num">розмір</th>
                  <th>завантажено</th>
                  <th />
                </tr>
              </thead>
              <tbody>
                {files.map((f) => (
                  <tr key={f.id}>
                    <td>{f.name || <span className="admin-mono">{short(f.id)}</span>}</td>
                    <td>{f.service}</td>
                    <td>{f.contentType}</td>
                    <td className="num">{formatBytes(f.sizeBytes)}</td>
                    <td>{formatTime(f.createdAt)}</td>
                    <td className="actions">
                      <AdminActionButton api={api} userId={userId} action="delete_file" input={{ fileId: f.id }} label="видалити" danger onDone={refresh} />
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Panel>
    </>
  );
}

function BillingTab({ api, userId, onChanged }: { api: Api; userId: string; onChanged: () => void }) {
  const loadBilling = useCallback(() => api.admin.billing(userId), [api, userId]);
  const { data, error, reload } = useLoad(loadBilling);
  const refresh = () => {
    reload();
    onChanged();
  };
  const billing = data?.billing;
  const sub = billing?.subscription;
  const btn = (action: AdminAction, extra: Partial<Parameters<typeof AdminActionButton>[0]> = {}) => (
    <AdminActionButton api={api} userId={userId} action={action} onDone={refresh} {...extra} />
  );
  if (!data) return <Loading error={error} />;
  if (!billing) return <Unavailable services={data.unavailable} />;
  return (
    <>
      <Panel
        title={`План ${billing.plan}`}
        actions={
          <>
            {btn("grant_plan", { fields: ["plan", "until"], description: "План діятиме до вказаної дати без оплати й не продовжиться сам." })}
            {sub && !sub.cancelAtPeriodEnd && btn("cancel_subscription")}
            {sub && btn("end_subscription", { danger: true, description: "Період закінчиться зараз; якщо підписка не скасована, спробуємо продовжити її з картки." })}
          </>
        }
      >
        <dl className="admin-facts">
          <dt>сховище</dt>
          <dd>{formatBytes(billing.entitlements?.storageBytes)}</dd>
          <dt>ШІ на день</dt>
          <dd>{formatMicros(billing.entitlements?.aiDailyMicros)}</dd>
          <dt>картка</dt>
          <dd>{billing.paymentMethod || "—"}</dd>
          {sub && (
            <>
              <dt>підписка</dt>
              <dd>
                {sub.plan}, {sub.period}, {sub.status}
                {sub.retries > 0 && `, спроб ${sub.retries}`}
              </dd>
              <dt>період</dt>
              <dd>
                {formatTime(sub.periodStart)} — {formatTime(sub.periodEnd)}
                {sub.cancelAtPeriodEnd && " (не продовжиться)"}
              </dd>
              {sub.nextPlan && (
                <>
                  <dt>далі</dt>
                  <dd>
                    {sub.nextPlan}, {sub.nextPeriod}
                  </dd>
                </>
              )}
            </>
          )}
        </dl>
      </Panel>
      <Panel title="Платежі">
        {billing.payments.length === 0 ? (
          <p className="muted">Платежів немає.</p>
        ) : (
          <table className="admin-table">
            <thead>
              <tr>
                <th>час</th>
                <th>тип</th>
                <th>план</th>
                <th className="num">сума</th>
                <th>стан</th>
              </tr>
            </thead>
            <tbody>
              {billing.payments.map((p) => (
                <tr key={p.id}>
                  <td>{formatTime(p.createdAt)}</td>
                  <td>{p.kind}</td>
                  <td>
                    {p.plan}, {p.period}
                  </td>
                  <td className="num">{formatMoney(p.amount, p.currency)}</td>
                  <td>
                    <span className={`admin-tag ${p.status}`}>{p.status}</span> {p.failure}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </Panel>
      <Panel title="Оформлення">
        {billing.checkouts.length === 0 ? (
          <p className="muted">Оформлень немає.</p>
        ) : (
          <table className="admin-table">
            <thead>
              <tr>
                <th>час</th>
                <th>план</th>
                <th className="num">сума</th>
                <th>стан</th>
              </tr>
            </thead>
            <tbody>
              {billing.checkouts.map((c) => (
                <tr key={c.id}>
                  <td>{formatTime(c.createdAt)}</td>
                  <td>
                    {c.plan}, {c.period}
                  </td>
                  <td className="num">{formatMoney(c.amount, c.currency)}</td>
                  <td>
                    <span className={`admin-tag ${c.status}`}>{c.status}</span> {c.failure}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </Panel>
    </>
  );
}

function ChatTab({ api, userId }: { api: Api; userId: string }) {
  const [conversation, setConversation] = useState("");
  const loadChat = useCallback(() => api.admin.chat(userId, conversation), [api, userId, conversation]);
  const { data, error } = useLoad(loadChat);
  const conversations = data?.conversations?.conversations ?? [];
  const messages = [...(data?.messages?.messages ?? [])].reverse();
  const reports = data?.reports?.reports ?? [];
  if (!data) return <Loading error={error} />;
  return (
    <>
      {data.unavailable.length > 0 && <Unavailable services={data.unavailable} />}
      <div className="admin-row" role="radiogroup" aria-label="розмова">
        <button role="radio" aria-checked={conversation === ""} className={conversation === "" ? "chip active" : "chip"} onClick={() => setConversation("")}>
          усі
        </button>
        {conversations.map((c) => (
          <button key={c.id} role="radio" aria-checked={conversation === c.id} className={conversation === c.id ? "chip active" : "chip"} onClick={() => setConversation(c.id)}>
            {formatTime(c.updatedAt)} · {formatCount(c.messages)}
          </button>
        ))}
      </div>
      <Panel title="Повідомлення">
        {messages.length === 0 ? (
          <p className="muted">Повідомлень немає.</p>
        ) : (
          <div className="admin-messages">
            {messages.map((m) => (
              <div key={m.id} className={`admin-message ${m.role}`}>
                <div className="meta">
                  <span>{formatTime(m.createdAt)}</span>
                  {m.route && <span>{m.route}</span>}
                </div>
                {m.text}
              </div>
            ))}
          </div>
        )}
      </Panel>
      <Panel title="Звернення">
        {reports.length === 0 ? (
          <p className="muted">Звернень немає.</p>
        ) : (
          reports.map((r) => (
            <div key={r.id} className="stack">
              <div className="admin-row">
                <strong>{r.title}</strong>
                <span className="admin-tag">{r.kind}</span>
                <span className="admin-tag">{r.status}</span>
                <span className="muted small">{formatTime(r.createdAt)}</span>
                <a className="link" {...linkProps({ page: "reports", id: r.id })}>
                  відкрити
                </a>
              </div>
              <p className="small">{r.summary}</p>
            </div>
          ))
        )}
      </Panel>
    </>
  );
}

function JournalTab({ api, userId }: { api: Api; userId: string }) {
  const loadJournal = useCallback(() => api.admin.journal(userId), [api, userId]);
  const { data, error } = useLoad(loadJournal);
  if (!data) return <Loading error={error} />;
  return (
    <>
      <Panel title="Дії адмінів">
        {data.actions.length === 0 ? (
          <p className="muted">Адміни ще нічого не робили з цим акаунтом.</p>
        ) : (
          <div className="admin-scroll">
            <table className="admin-table">
              <thead>
                <tr>
                  <th>час</th>
                  <th>адмін</th>
                  <th>дія</th>
                  <th>причина</th>
                  <th>результат</th>
                </tr>
              </thead>
              <tbody>
                {data.actions.map((a) => (
                  <tr key={a.id}>
                    <td>{formatTime(a.at)}</td>
                    <td className="admin-mono">{short(a.adminId)}</td>
                    <td>
                      {ACTION_LABELS[a.action as AdminAction] ?? a.action}
                      {a.payload && Object.keys(a.payload).length > 0 && <div className="muted small">{dataSummary(a.payload)}</div>}
                    </td>
                    <td>{a.reason}</td>
                    <td>
                      <span className={`admin-tag ${a.outcome}`}>{a.outcome === "ok" ? "виконано" : a.outcome === "failed" ? "помилка" : "триває"}</span> {a.error}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Panel>
      <Panel title="Перегляди">
        {data.views.length === 0 ? (
          <p className="muted">Переглядів немає.</p>
        ) : (
          <table className="admin-table">
            <thead>
              <tr>
                <th>час</th>
                <th>адмін</th>
                <th>розділ</th>
              </tr>
            </thead>
            <tbody>
              {data.views.map((v, i) => (
                <tr key={`${v.at}-${i}`}>
                  <td>{formatTime(v.at)}</td>
                  <td className="admin-mono">{short(v.adminId)}</td>
                  <td>{v.section}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </Panel>
    </>
  );
}
