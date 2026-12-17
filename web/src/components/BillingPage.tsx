import { useCallback, useEffect, useState } from "react";
import type { Api, BillingOverview, BillingPeriod, Checkout, Payment, Plan, PlanCatalog, PlanId } from "../lib/api";
import { failureText, formatPrice, multiplier, periodLabel, planAction, planName, salesOpen, yearSaving } from "../lib/billing";
import { formatBytes } from "../lib/library";
import { navigate } from "../lib/route";
import { useAiUsage } from "../lib/usage";
import { AiUsageMeter } from "./AiUsageMeter";
import { ConfirmDialog } from "./DeckBrowser";
import { Segmented } from "./Segmented";
import "../billing.css";

type Props = {
  api: Api;
  checkout: string | null;
};

const date = new Intl.DateTimeFormat("uk", { dateStyle: "long" });
const dateTime = new Intl.DateTimeFormat("uk", { dateStyle: "medium", timeStyle: "short" });
const PAGE = 20;
const MAX_PAYMENTS = 100;
const POLLS = 20;
const POLL_MS = 1500;

function when(iso: string): string {
  return date.format(new Date(iso));
}

function message(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}

export function BillingPage({ api, checkout }: Props) {
  const [catalog, setCatalog] = useState<PlanCatalog | null>(null);
  const [overview, setOverview] = useState<BillingOverview | null>(null);
  const [payments, setPayments] = useState<Payment[] | null>(null);
  const [shown, setShown] = useState(PAGE);
  const [period, setPeriod] = useState<BillingPeriod>("month");
  const [busy, setBusy] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<Checkout | null>(null);
  const [confirmCancel, setConfirmCancel] = useState(false);
  const { usage } = useAiUsage(api);

  const load = useCallback(async () => {
    try {
      const [c, o, p] = await Promise.all([api.billing.plans(), api.billing.overview(), api.billing.payments(shown)]);
      setCatalog(c);
      setOverview(o);
      setPayments(p);
      if (o.subscription) setPeriod((prev) => (prev === "month" && o.subscription?.period === "year" ? "year" : prev));
    } catch (e) {
      setError(message(e));
    }
  }, [api, shown]);

  useEffect(() => {
    void load();
  }, [load]);

  useEffect(() => {
    if (!checkout) return;
    let cancelled = false;
    let timer = 0;
    const poll = async (left: number) => {
      try {
        const c = await api.billing.checkoutStatus(checkout);
        if (cancelled) return;
        if (c.status === "open" && left > 0) {
          timer = window.setTimeout(() => void poll(left - 1), POLL_MS);
          return;
        }
        setResult(c);
        navigate({ page: "billing", checkout: null }, true);
        await load();
      } catch (e) {
        if (!cancelled) setError(message(e));
      }
    };
    void poll(POLLS);
    return () => {
      cancelled = true;
      window.clearTimeout(timer);
    };
  }, [api, checkout, load]);

  const run = async (key: string, action: () => Promise<unknown>) => {
    setBusy(key);
    setError(null);
    try {
      await action();
      await load();
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(null);
    }
  };

  const buy = (plan: PlanId, p: BillingPeriod) =>
    run(`${plan}-${p}`, async () => {
      const c = await api.billing.checkout(plan, p);
      window.location.assign(c.url);
      await new Promise(() => undefined);
    });

  if (!catalog || !overview) {
    return <section className="stack billing-page">{error ? <p className="notice" role="alert">{error}</p> : <p className="empty">завантаження…</p>}</section>;
  }

  const free = catalog.plans.find((p) => p.id === "free");
  const sub = overview.subscription;
  const selling = salesOpen(catalog.provider);

  return (
    <section className="stack billing-page">
      <div className="page-head">
        <h1 className="section-title">Підписка</h1>
        <p className="muted">Більше місця в бібліотеці й більше ШІ щодня.</p>
      </div>

      {catalog.provider === "fake" && (
        <div className="notice billing-test" role="note">
          <span>Тестові платежі: справжні гроші не списуються, картки — вигадані.</span>
          {sub && (
            <button className="link" disabled={busy !== null} onClick={() => void run("end", () => api.billing.fake.endPeriod())}>
              завершити період зараз
            </button>
          )}
        </div>
      )}

      {!selling && (
        <div className="notice" role="note">
          <span>Платні плани ще не продаються.</span>
        </div>
      )}

      {result && <CheckoutResult checkout={result} onClose={() => setResult(null)} />}
      {error && (
        <p className="notice" role="alert">
          {error}
        </p>
      )}

      <div className="panel billing-current">
        <div className="billing-current-head">
          <span className="muted">ваш план</span>
          <strong className="billing-plan-name">{planName(overview.plan)}</strong>
          {sub && (
            <span className="muted">
              {formatPrice(catalog.plans.find((p) => p.id === sub.plan)?.prices[sub.period] ?? 0, catalog.currency)} / {periodLabel(sub.period)}
            </span>
          )}
        </div>
        <Status overview={overview} catalog={catalog} selling={selling} busy={busy} onResume={() => void run("resume", () => api.billing.resume())} onKeep={() => sub && void run("keep", () => api.billing.schedule(sub.plan, sub.period))} onPayNow={() => sub && void buy(sub.plan, sub.period)} />
        <ul className="billing-limits">
          <li>
            <span className="muted">бібліотека</span> {formatBytes(overview.limits.storageBytes)}
          </li>
          <li className="billing-ai">
            <span className="muted">ШІ сьогодні</span> <AiUsageMeter usage={usage} />
          </li>
        </ul>
        {(overview.method || overview.lastPayment) && (
          <p className="muted billing-method">
            {overview.method && <>картка: {overview.method}</>}
            {overview.method && overview.lastPayment && " · "}
            {overview.lastPayment && (
              <>
                остання оплата: {when(overview.lastPayment.paidAt)}, {formatPrice(overview.lastPayment.amount, overview.lastPayment.currency)}
              </>
            )}
          </p>
        )}
      </div>

      <div className="billing-period">
        <Segmented
          label="період оплати"
          items={[
            { id: "month", label: "щомісяця" },
            { id: "year", label: "щороку" },
          ]}
          active={period}
          onSelect={setPeriod}
        />
      </div>

      <div className="billing-plans">
        {catalog.plans.map((plan) => (
          <PlanCard
            key={plan.id}
            plan={plan}
            free={free}
            period={period}
            currency={catalog.currency}
            overview={overview}
            selling={selling}
            busy={busy}
            onBuy={() => void buy(plan.id, period)}
            onSchedule={() => void run(`${plan.id}-${period}`, () => api.billing.schedule(plan.id, period))}
            onCancel={() => setConfirmCancel(true)}
          />
        ))}
      </div>

      {payments && (
        <div className="stack billing-history">
          <h2 className="billing-subtitle">Історія оплат</h2>
          {payments.length === 0 ? (
            <p className="muted">Оплат ще не було.</p>
          ) : (
            <table className="billing-table">
              <thead>
                <tr>
                  <th>дата</th>
                  <th>що</th>
                  <th>сума</th>
                  <th>стан</th>
                </tr>
              </thead>
              <tbody>
                {payments.map((p) => (
                  <tr key={p.id}>
                    <td>{dateTime.format(new Date(p.createdAt))}</td>
                    <td>
                      {planName(p.plan)}, {periodLabel(p.period)}
                      {p.kind === "renewal" && <span className="muted"> · продовження</span>}
                    </td>
                    <td>{formatPrice(p.amount, p.currency)}</td>
                    <td className={`billing-status ${p.status}`}>{p.status === "succeeded" ? "оплачено" : p.status === "failed" ? failureText(p.failure) : "обробляється"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
          {payments.length >= shown && shown < MAX_PAYMENTS && (
            <button className="link billing-more" onClick={() => setShown(Math.min(shown + PAGE, MAX_PAYMENTS))}>
              показати ще
            </button>
          )}
        </div>
      )}

      {confirmCancel && sub && (
        <ConfirmDialog
          title="Скасувати підписку?"
          text={sub.status === "past_due" ? "Підписка завершиться одразу, план стане безкоштовним." : `План ${planName(sub.plan)} діятиме до ${when(sub.periodEnd)}, далі — безкоштовний. Файли залишаться, але нові не вмістяться, якщо бібліотека більша за безкоштовну.`}
          confirm="скасувати підписку"
          onClose={() => setConfirmCancel(false)}
          onConfirm={async () => {
            await api.billing.cancel();
            setConfirmCancel(false);
            await load();
          }}
        />
      )}
    </section>
  );
}

function CheckoutResult({ checkout, onClose }: { checkout: Checkout; onClose: () => void }) {
  const text =
    checkout.status === "paid"
      ? `Оплачено ${formatPrice(checkout.amount, checkout.currency)}. План ${planName(checkout.plan)} уже діє.`
      : checkout.status === "failed"
        ? `Не вдалося оплатити: ${failureText(checkout.failure)}.`
        : checkout.status === "expired"
          ? "Час на оплату минув. Спробуйте ще раз."
          : "Оплата ще обробляється. Оновіть сторінку трохи згодом.";
  return (
    <div className={`notice billing-result ${checkout.status}`} role="status">
      <span>{text}</span>
      <button className="link" onClick={onClose}>
        закрити
      </button>
    </div>
  );
}

type StatusProps = {
  overview: BillingOverview;
  catalog: PlanCatalog;
  selling: boolean;
  busy: string | null;
  onResume: () => void;
  onKeep: () => void;
  onPayNow: () => void;
};

function Status({ overview, catalog, selling, busy, onResume, onKeep, onPayNow }: StatusProps) {
  const sub = overview.subscription;
  if (!sub) return <p className="muted">{selling ? "Безкоштовно назавжди. Оберіть план нижче, щоб отримати більше." : "Безкоштовно назавжди."}</p>;
  if (!selling) return <p>Діє до {when(sub.periodEnd)}, потім — безкоштовний.</p>;
  if (sub.status === "past_due") {
    return (
      <div className="billing-warning" role="alert">
        <p>
          Не вдалося списати оплату за продовження. {sub.retryAt ? `Наступна спроба — ${dateTime.format(new Date(sub.retryAt))}.` : ""} План діє, поки тривають спроби.
        </p>
        <button className="primary" disabled={busy !== null} onClick={onPayNow}>
          оплатити зараз
        </button>
      </div>
    );
  }
  if (sub.cancelAtPeriodEnd) {
    return (
      <p>
        Діє до {when(sub.periodEnd)}, потім — безкоштовний.{" "}
        <button className="link" disabled={busy !== null} onClick={onResume}>
          не скасовувати
        </button>
      </p>
    );
  }
  const price = sub.next ? (catalog.plans.find((p) => p.id === sub.next?.plan)?.prices[sub.next.period] ?? 0) : (catalog.plans.find((p) => p.id === sub.plan)?.prices[sub.period] ?? 0);
  return (
    <p>
      Наступне списання {when(sub.periodEnd)} — {formatPrice(price, catalog.currency)}.
      {sub.next && (
        <>
          {" "}
          З цієї дати план зміниться на {planName(sub.next.plan)} ({periodLabel(sub.next.period)}).{" "}
          <button className="link" disabled={busy !== null} onClick={onKeep}>
            залишити поточний
          </button>
        </>
      )}
    </p>
  );
}

type CardProps = {
  plan: Plan;
  free: Plan | undefined;
  period: BillingPeriod;
  currency: string;
  overview: BillingOverview;
  selling: boolean;
  busy: string | null;
  onBuy: () => void;
  onSchedule: () => void;
  onCancel: () => void;
};

function PlanCard({ plan, free, period, currency, overview, selling, busy, onBuy, onSchedule, onCancel }: CardProps) {
  const action = planAction(overview, plan.id, period, selling);
  const price = plan.prices[period];
  const saving = period === "year" ? yearSaving(plan.prices.month ?? 0, plan.prices.year ?? 0) : 0;
  const base = free?.limits;
  const pending = busy === `${plan.id}-${period}`;
  const current = action.kind === "current";
  return (
    <article className={current ? "panel billing-plan current" : "panel billing-plan"}>
      <h2 className="billing-plan-title">{planName(plan.id)}</h2>
      <p className="billing-price">
        {price ? (
          <>
            <strong>{formatPrice(price, currency)}</strong> <span className="muted">/ {periodLabel(period)}</span>
          </>
        ) : (
          <strong>{formatPrice(0, currency)}</strong>
        )}
        {saving > 0 && <span className="badge"> −{saving}%</span>}
      </p>
      <ul className="billing-features">
        <li>
          {formatBytes(plan.limits.storageBytes)} у бібліотеці {base && <span className="badge">{multiplier(plan.limits.storageBytes, base.storageBytes)}</span>}
        </li>
        <li>
          {base && plan.limits.aiDailyMicros > base.aiDailyMicros ? "більше ШІ щодня в редакторі й асистенті" : "ШІ щодня в редакторі й асистенті"}{" "}
          {base && <span className="badge">{multiplier(plan.limits.aiDailyMicros, base.aiDailyMicros)}</span>}
        </li>
      </ul>
      {action.kind === "current" ? (
        <button className="ghost" disabled>
          ваш план
        </button>
      ) : action.kind === "scheduled" ? (
        <button className="ghost" disabled>
          {plan.id === "free" ? "після завершення періоду" : "з наступного періоду"}
        </button>
      ) : action.kind === "closed" ? (
        <button className="ghost" disabled>
          ще не продається
        </button>
      ) : action.kind === "checkout" ? (
        <button className="primary" disabled={busy !== null} onClick={onBuy}>
          {pending ? "переходимо до оплати…" : overview.subscription ? "перейти й доплатити" : "оформити"}
        </button>
      ) : action.kind === "schedule" ? (
        <button className="ghost" disabled={busy !== null} onClick={onSchedule}>
          перейти з наступного періоду
        </button>
      ) : (
        <button className="ghost" disabled={busy !== null} onClick={onCancel}>
          скасувати підписку
        </button>
      )}
    </article>
  );
}
