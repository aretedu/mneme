import { useEffect, useState } from "react";
import type { Api } from "../lib/api";
import { initials } from "../lib/auth";
import { navigate } from "../lib/route";
import { SERVICE_LABELS, formatTime, num, primaryEmail, type AdminAccount } from "../lib/admin";
import { AdminSections } from "./AdminVisitors";
import "../admin.css";

const PAGE = 50;

export function AdminPage({ api, query }: { api: Api; query: string }) {
  const [text, setText] = useState(query);
  const [accounts, setAccounts] = useState<AdminAccount[] | null>(null);
  const [plans, setPlans] = useState<Record<string, string>>({});
  const [total, setTotal] = useState(0);
  const [unavailable, setUnavailable] = useState<string[]>([]);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      if (text.trim() !== query) navigate({ page: "admin", q: text.trim() }, true);
    }, 300);
    return () => window.clearTimeout(timer);
  }, [text, query]);

  useEffect(() => {
    let cancelled = false;
    setAccounts(null);
    setError(null);
    api.admin
      .users(query, 0, PAGE)
      .then((page) => {
        if (cancelled) return;
        setAccounts(page.accounts?.accounts ?? []);
        setTotal(num(page.accounts?.total));
        setPlans(page.plans?.plans ?? {});
        setUnavailable(page.unavailable);
      })
      .catch((e: unknown) => !cancelled && setError(e instanceof Error ? e.message : String(e)));
    return () => {
      cancelled = true;
    };
  }, [api, query]);

  const more = async () => {
    try {
      const page = await api.admin.users(query, accounts?.length ?? 0, PAGE);
      setAccounts((list) => [...(list ?? []), ...(page.accounts?.accounts ?? [])]);
      setPlans((p) => ({ ...p, ...(page.plans?.plans ?? {}) }));
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  };

  return (
    <section className="stack admin-page">
      <div className="page-head">
        <h1 className="section-title">Адмінка</h1>
        <span className="muted">{accounts ? `${total} користувачів` : ""}</span>
      </div>
      <AdminSections active="users" />
      <input
        className="field admin-search"
        type="search"
        placeholder="ім'я, пошта або id"
        aria-label="пошук користувачів"
        value={text}
        onChange={(e) => setText(e.target.value)}
        autoFocus
      />
      {unavailable.length > 0 && <Unavailable services={unavailable} />}
      {error && <p className="form-error">{error}</p>}
      {accounts === null ? (
        !error && <p className="empty">завантаження…</p>
      ) : accounts.length === 0 ? (
        <p className="empty">Нікого не знайдено.</p>
      ) : (
        <div className="admin-scroll">
          <table className="admin-table">
            <thead>
              <tr>
                <th>користувач</th>
                <th>пошта</th>
                <th>план</th>
                <th>стан</th>
                <th>зареєстрований</th>
                <th>востаннє</th>
              </tr>
            </thead>
            <tbody>
              {accounts.map((a) => (
                <tr key={a.id} className="clickable" onClick={() => navigate({ page: "admin-user", user: a.id, tab: "overview" })}>
                  <td>
                    <a
                      className="admin-user-name"
                      href={`/admin/u/${a.id}`}
                      onClick={(e) => {
                        e.preventDefault();
                      }}
                    >
                      {a.avatarUrl ? <img className="avatar" src={a.avatarUrl} alt="" referrerPolicy="no-referrer" /> : <span className="avatar">{initials(a.displayName)}</span>}
                      <span>{a.displayName || "без імені"}</span>
                    </a>
                  </td>
                  <td>{primaryEmail(a) || "—"}</td>
                  <td>{plans[a.id] ?? "—"}</td>
                  <td>
                    <AccountTags account={a} />
                  </td>
                  <td>{formatTime(a.createdAt)}</td>
                  <td>{formatTime(a.lastSeenAt)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {accounts && accounts.length < total && (
        <button className="link" onClick={() => void more()}>
          ще
        </button>
      )}
    </section>
  );
}

export function AccountTags({ account }: { account: AdminAccount }) {
  return (
    <span className="admin-row">
      {account.role === "admin" && <span className="admin-tag admin">адмін</span>}
      {account.blockedAt && <span className="admin-tag blocked">заблокований</span>}
      {account.role !== "admin" && !account.blockedAt && <span className="muted">—</span>}
    </span>
  );
}

export function Unavailable({ services }: { services: string[] }) {
  return (
    <div className="notice" role="status">
      <span>Не відповідає: {services.map((s) => SERVICE_LABELS[s] ?? s).join(", ")}. Решта даних актуальна.</span>
    </div>
  );
}
