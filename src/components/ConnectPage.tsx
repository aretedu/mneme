import { useEffect, useState } from "react";
import { ApiError, type AgentScope, type Api, type ConnectRequest } from "../lib/api";
import { linkProps } from "../lib/route";

type Props = {
  api: Api;
  request: string | null;
  error: string | null;
};

export function ConnectPage({ api, request, error }: Props) {
  const [pending, setPending] = useState<ConnectRequest | null>(null);
  const [scope, setScope] = useState<AgentScope>("write");
  const [problem, setProblem] = useState<string | null>(error ? `Застосунок надіслав неправильний запит на доступ (${error}).` : null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    if (!request) return;
    let cancelled = false;
    api.connect
      .get(request)
      .then((p) => {
        if (cancelled) return;
        setPending(p);
        setScope(p.scope);
      })
      .catch((e) => {
        if (cancelled) return;
        setProblem(e instanceof ApiError && e.status === 404 ? "Запит на доступ застарів або вже використаний. Почніть підключення в застосунку ще раз." : e instanceof Error ? e.message : String(e));
      });
    return () => {
      cancelled = true;
    };
  }, [api, request]);

  const decide = async (approve: boolean) => {
    if (!request) return;
    setBusy(true);
    try {
      const { redirect } = await api.connect.decide(request, approve, scope);
      window.location.assign(redirect);
    } catch (e) {
      setProblem(e instanceof Error ? e.message : String(e));
      setBusy(false);
    }
  };

  return (
    <section className="connect">
      <div className="connect-card">
        {problem ? (
          <>
            <h1 className="section-title">Не вдалося підключити</h1>
            <p className="muted">{problem}</p>
            <a className="ghost panel-link" {...linkProps({ page: "agents" })}>
              до ШІ-агентів
            </a>
          </>
        ) : !pending ? (
          <p className="empty">завантаження…</p>
        ) : (
          <>
            <h1 className="section-title">Доступ для «{pending.clientName}»</h1>
            <p>
              Застосунок хоче працювати з вашими колодами mneme через MCP. Після дозволу вас поверне на <strong className="mono">{pending.redirectHost}</strong>.
            </p>
            <fieldset className="scope-choice">
              <legend className="small muted">що дозволити</legend>
              <label className={scope === "read" ? "scope-option active" : "scope-option"}>
                <input type="radio" name="scope" checked={scope === "read"} onChange={() => setScope("read")} />
                <span>
                  <strong>Лише читання</strong>
                  <span className="muted small">бачити колоди й картки</span>
                </span>
              </label>
              <label className={scope === "write" ? "scope-option active" : pending.scope === "read" ? "scope-option disabled" : "scope-option"}>
                <input type="radio" name="scope" checked={scope === "write"} disabled={pending.scope === "read"} onChange={() => setScope("write")} />
                <span>
                  <strong>Читання і зміни</strong>
                  <span className="muted small">створювати, змінювати й видаляти картки та колоди, крім позначених «Не змінюється ШІ»</span>
                </span>
              </label>
            </fieldset>
            <p className="muted small">Доступ можна відкликати будь-коли на сторінці ШІ-агентів.</p>
            <div className="row">
              <button className="ghost" disabled={busy} onClick={() => void decide(false)}>
                відхилити
              </button>
              <button className="primary" disabled={busy} onClick={() => void decide(true)}>
                {busy ? "…" : "дозволити"}
              </button>
            </div>
          </>
        )}
      </div>
    </section>
  );
}
