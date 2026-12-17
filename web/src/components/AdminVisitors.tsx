import { useCallback, useEffect, useState, type ReactNode } from "react";
import type { Api } from "../lib/api";
import { linkProps, navigate } from "../lib/route";
import {
  VISITOR_KINDS,
  VISITOR_KIND_LABELS,
  browserLabel,
  countryLabel,
  formatTime,
  referrerLabel,
  short,
  type PageView,
  type UserVisits,
  type Visitor,
  type VisitorCursor,
  type VisitorDetail,
  type VisitorKind,
  type VisitsSummary,
} from "../lib/admin";
import { Segmented } from "./Segmented";
import "../admin.css";

const PERIODS = [
  { id: "7", label: "7 днів" },
  { id: "30", label: "30 днів" },
  { id: "90", label: "90 днів" },
] as const;

type Period = (typeof PERIODS)[number]["id"];

function message(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}

export function AdminSections({ active }: { active: "users" | "visitors" }) {
  return (
    <nav className="admin-tabs" aria-label="розділи адмінки">
      <a className={active === "users" ? "chip active" : "chip"} aria-current={active === "users" ? "page" : undefined} {...linkProps({ page: "admin", q: "" })}>
        Користувачі
      </a>
      <a
        className={active === "visitors" ? "chip active" : "chip"}
        aria-current={active === "visitors" ? "page" : undefined}
        {...linkProps({ page: "admin-visitors", kind: "", ip: "" })}
      >
        Відвідувачі
      </a>
    </nav>
  );
}

export function AdminVisitorsPage({ api, kind, ip }: { api: Api; kind: VisitorKind; ip: string }) {
  const [text, setText] = useState(ip);
  const [visitors, setVisitors] = useState<Visitor[] | null>(null);
  const [next, setNext] = useState<VisitorCursor | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      if (text.trim() !== ip) navigate({ page: "admin-visitors", kind, ip: text.trim() }, true);
    }, 300);
    return () => window.clearTimeout(timer);
  }, [text, ip, kind]);

  useEffect(() => {
    let cancelled = false;
    setVisitors(null);
    setError(null);
    api.admin
      .visitors(kind, ip)
      .then((page) => {
        if (cancelled) return;
        setVisitors(page.visitors);
        setNext(page.next);
      })
      .catch((e: unknown) => !cancelled && setError(message(e)));
    return () => {
      cancelled = true;
    };
  }, [api, kind, ip]);

  const more = async () => {
    if (!next) return;
    try {
      const page = await api.admin.visitors(kind, ip, next);
      setVisitors((list) => [...(list ?? []), ...page.visitors]);
      setNext(page.next);
    } catch (e) {
      setError(message(e));
    }
  };

  return (
    <section className="stack admin-page">
      <div className="page-head">
        <h1 className="section-title">Адмінка</h1>
      </div>
      <AdminSections active="visitors" />
      <Summary api={api} />
      <div className="admin-row">
        <Segmented
          items={VISITOR_KINDS.map((k) => ({ id: k || "all", label: VISITOR_KIND_LABELS[k] }))}
          active={kind || "all"}
          onSelect={(id) => navigate({ page: "admin-visitors", kind: id === "all" ? "" : (id as VisitorKind), ip }, true)}
          label="хто відвідував"
        />
        <input
          className="field admin-search"
          type="search"
          placeholder="IP або його початок"
          aria-label="пошук за IP"
          value={text}
          onChange={(e) => setText(e.target.value)}
        />
      </div>
      {error && <p className="form-error">{error}</p>}
      {visitors === null ? (
        !error && <p className="empty">завантаження…</p>
      ) : visitors.length === 0 ? (
        <p className="empty">Нікого не знайдено.</p>
      ) : (
        <VisitorsTable visitors={visitors} />
      )}
      {next && (
        <button className="link" onClick={() => void more()}>
          ще
        </button>
      )}
    </section>
  );
}

function Summary({ api }: { api: Api }) {
  const [period, setPeriod] = useState<Period>("30");
  const [summary, setSummary] = useState<VisitsSummary | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    setError(null);
    api.admin
      .visitsSummary(Number(period))
      .then((s) => !cancelled && setSummary(s))
      .catch((e: unknown) => !cancelled && setError(message(e)));
    return () => {
      cancelled = true;
    };
  }, [api, period]);

  const peak = Math.max(1, ...(summary?.daily ?? []).map((d) => d.views));

  return (
    <div className="stack">
      <Segmented items={[...PERIODS]} active={period} onSelect={setPeriod} label="період" />
      {error && <p className="form-error">{error}</p>}
      {summary && (
        <>
          <div className="admin-stats">
            <Stat label="відвідувачів" value={summary.visitors} />
            <Stat label="гостей" value={summary.guests} />
            <Stat label="користувачів" value={summary.users} />
            <Stat label="переглядів" value={summary.views} />
            <Stat label="ботів" value={summary.bots} />
          </div>
          {summary.daily.length > 0 && (
            <div className="panel">
              <div className="admin-spark" aria-label="перегляди людей за днями">
                {summary.daily.map((d) => (
                  <span key={d.day} title={`${d.day}: ${d.visitors} відвідувачів, ${d.views} переглядів`} style={{ height: `${Math.max(4, (d.views * 100) / peak)}%` }} />
                ))}
              </div>
            </div>
          )}
          <div className="admin-grid">
            <Top title="Сторінки" rows={summary.paths} label={(k) => k} />
            <Top title="Звідки прийшли" rows={summary.referrers} label={referrerLabel} />
            <Top title="Країни" rows={summary.countries} label={countryLabel} />
          </div>
        </>
      )}
    </div>
  );
}

function Stat({ label, value }: { label: string; value: number }) {
  return (
    <div className="panel admin-stat">
      <span className="admin-stat-value">{value}</span>
      <span className="muted">{label}</span>
    </div>
  );
}

function Top({ title, rows, label }: { title: string; rows: { key: string; n: number }[]; label: (key: string) => string }) {
  return (
    <div className="panel">
      <h2 className="admin-subtitle">{title}</h2>
      {rows.length === 0 ? (
        <p className="muted">поки порожньо</p>
      ) : (
        <table className="admin-table">
          <tbody>
            {rows.map((r) => (
              <tr key={r.key}>
                <td>{label(r.key)}</td>
                <td className="num">{r.n}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}

function VisitorName({ visitor }: { visitor: Visitor }) {
  return (
    <span className="admin-row">
      {visitor.userId ? (
        <a className="link" {...linkProps({ page: "admin-user", user: visitor.userId, tab: "visits" })} onClick={(e) => e.stopPropagation()}>
          {visitor.userName || "без імені"}
        </a>
      ) : (
        <span>гість</span>
      )}
      <span className="admin-mono muted">{short(visitor.id)}</span>
      {visitor.bot && <span className="admin-tag pending">бот</span>}
    </span>
  );
}

function VisitorsTable({ visitors, linkUsers = true }: { visitors: Visitor[]; linkUsers?: boolean }) {
  return (
    <div className="admin-scroll">
      <table className="admin-table">
        <thead>
          <tr>
            <th>відвідувач</th>
            <th>IP</th>
            <th>країна</th>
            <th>браузер</th>
            <th className="num">переглядів</th>
            <th>вперше</th>
            <th>востаннє</th>
          </tr>
        </thead>
        <tbody>
          {visitors.map((v) => (
            <tr key={v.id} className="clickable" onClick={() => navigate({ page: "admin-visitor", visitor: v.id })}>
              <td>{linkUsers ? <VisitorName visitor={v} /> : <span className="admin-mono">{short(v.id)}</span>}</td>
              <td className="admin-mono">{v.ip || "—"}</td>
              <td>{countryLabel(v.country)}</td>
              <td title={v.userAgent}>{browserLabel(v.userAgent)}</td>
              <td className="num">{v.views}</td>
              <td>{formatTime(v.firstSeenAt)}</td>
              <td>{formatTime(v.lastSeenAt)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function ViewsTable({ views, showVisitor = false }: { views: PageView[]; showVisitor?: boolean }) {
  if (views.length === 0) return <p className="empty">Переглядів немає.</p>;
  return (
    <div className="admin-scroll">
      <table className="admin-table">
        <thead>
          <tr>
            <th>час</th>
            <th>сторінка</th>
            <th>звідки</th>
            <th>IP</th>
            <th>країна</th>
            {showVisitor && <th>пристрій</th>}
          </tr>
        </thead>
        <tbody>
          {views.map((v) => (
            <tr key={v.id}>
              <td>{formatTime(v.at)}</td>
              <td className="admin-mono">{v.path}</td>
              <td>{v.referrer ? referrerLabel(v.referrer) : <span className="muted">—</span>}</td>
              <td className="admin-mono">{v.ip || "—"}</td>
              <td>{countryLabel(v.country)}</td>
              {showVisitor && (
                <td>
                  <a className="link admin-mono" {...linkProps({ page: "admin-visitor", visitor: v.visitorId })}>
                    {short(v.visitorId)}
                  </a>
                </td>
              )}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function useViews<T extends { views: PageView[] }>(load: (before: string) => Promise<T>) {
  const [data, setData] = useState<T | null>(null);
  const [views, setViews] = useState<PageView[]>([]);
  const [done, setDone] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    setData(null);
    setError(null);
    load("")
      .then((d) => {
        if (cancelled) return;
        setData(d);
        setViews(d.views);
        setDone(d.views.length < 100);
      })
      .catch((e: unknown) => !cancelled && setError(message(e)));
    return () => {
      cancelled = true;
    };
  }, [load]);

  const more = async () => {
    const last = views.at(-1);
    if (!last) return;
    try {
      const d = await load(last.at);
      setViews((list) => [...list, ...d.views]);
      setDone(d.views.length < 100);
    } catch (e) {
      setError(message(e));
    }
  };

  return { data, views, done, error, more };
}

function Facts({ items }: { items: [string, ReactNode][] }) {
  return (
    <dl className="admin-facts">
      {items.map(([k, v]) => (
        <div key={k} style={{ display: "contents" }}>
          <dt>{k}</dt>
          <dd>{v}</dd>
        </div>
      ))}
    </dl>
  );
}

export function AdminVisitorPage({ api, visitorId }: { api: Api; visitorId: string }) {
  const load = useCallback((before: string) => api.admin.visitor(visitorId, before), [api, visitorId]);
  const { data, views, done, error, more } = useViews<VisitorDetail>(load);
  const v = data?.visitor;

  return (
    <section className="stack admin-page">
      <a className="link back-link" {...linkProps({ page: "admin-visitors", kind: "", ip: "" })}>
        до відвідувачів
      </a>
      <div className="admin-head">
        <h1 className="section-title">{v ? (v.userId ? v.userName || "без імені" : "Гість") : "…"}</h1>
        {v?.bot && <span className="admin-tag pending">бот</span>}
      </div>
      {error && <p className="form-error">{error}</p>}
      {v && (
        <div className="panel">
          <Facts
            items={[
              ["id", <span className="admin-mono">{v.id}</span>],
              [
                "користувач",
                v.userId ? (
                  <a className="link" {...linkProps({ page: "admin-user", user: v.userId, tab: "visits" })}>
                    {v.userName || v.userId}
                  </a>
                ) : (
                  "не входив"
                ),
              ],
              ["IP", <span className="admin-mono">{v.ip || "—"}</span>],
              ["країна", countryLabel(v.country)],
              ["браузер", <span title={v.userAgent}>{browserLabel(v.userAgent)}</span>],
              ["user agent", <span className="admin-mono">{v.userAgent || "—"}</span>],
              ["вперше", formatTime(v.firstSeenAt)],
              ["востаннє", formatTime(v.lastSeenAt)],
              ["переглядів", v.views],
            ]}
          />
        </div>
      )}
      {data && <ViewsTable views={views} />}
      {data && !done && (
        <button className="link" onClick={() => void more()}>
          ще
        </button>
      )}
    </section>
  );
}

export function UserVisitsTab({ api, userId }: { api: Api; userId: string }) {
  const load = useCallback((before: string) => api.admin.userVisits(userId, before), [api, userId]);
  const { data, views, done, error, more } = useViews<UserVisits>(load);

  if (!data) return error ? <p className="form-error">{error}</p> : <p className="empty">завантаження…</p>;
  if (data.visitors.length === 0) return <p className="empty">Візитів не записано. Записуються перегляди з цього браузера після входу і до нього.</p>;

  return (
    <div className="stack">
      <h2 className="admin-subtitle">Пристрої</h2>
      <VisitorsTable visitors={data.visitors} linkUsers={false} />
      <h2 className="admin-subtitle">Перегляди</h2>
      <ViewsTable views={views} showVisitor={data.visitors.length > 1} />
      {error && <p className="form-error">{error}</p>}
      {!done && (
        <button className="link" onClick={() => void more()}>
          ще
        </button>
      )}
    </div>
  );
}
