import { useEffect, useState } from "react";
import type { Api, FakeCheckout } from "../lib/api";
import { formatPrice, periodLabel, planName, testCardNote } from "../lib/billing";
import { linkProps, navigate } from "../lib/route";
import "../billing.css";

type Props = {
  api: Api;
  checkout: string;
};

function spaced(number: string): string {
  return number.replace(/(\d{4})(?=\d)/g, "$1 ");
}

export function FakeCheckoutPage({ api, checkout }: Props) {
  const [data, setData] = useState<FakeCheckout | null>(null);
  const [card, setCard] = useState("4242 4242 4242 4242");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    api.billing.fake
      .show(checkout)
      .then((c) => !cancelled && setData(c))
      .catch((e: unknown) => !cancelled && setError(e instanceof Error ? e.message : String(e)));
    return () => {
      cancelled = true;
    };
  }, [api, checkout]);

  const pay = async () => {
    setBusy(true);
    setError(null);
    try {
      await api.billing.fake.pay(checkout, card);
      navigate({ page: "billing", checkout }, true);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      setBusy(false);
    }
  };

  return (
    <section className="fake-checkout">
      <div className="panel fake-checkout-card">
        <p className="fake-checkout-flag">тестова оплата · гроші не списуються</p>
        {!data ? (
          error ? (
            <p className="notice" role="alert">
              {error}
            </p>
          ) : (
            <p className="empty">завантаження…</p>
          )
        ) : (
          <>
            <h1 className="billing-plan-title">
              mneme {planName(data.plan)}, {periodLabel(data.period)}
            </h1>
            <p className="billing-price">
              <strong>{formatPrice(data.amount, data.currency)}</strong>
              {data.credit > 0 && <span className="muted"> з урахуванням {formatPrice(data.credit, data.currency)} за невикористаний період</span>}
            </p>
            {data.status !== "open" ? (
              <p className="notice">Ця оплата вже {data.status === "paid" ? "проведена" : data.status === "failed" ? "відхилена" : "недійсна"}.</p>
            ) : (
              <form
                className="stack fake-checkout-form"
                onSubmit={(e) => {
                  e.preventDefault();
                  void pay();
                }}
              >
                <label className="fake-checkout-field">
                  <span className="muted">номер картки</span>
                  <input className="field" inputMode="numeric" autoComplete="off" value={card} maxLength={23} onChange={(e) => setCard(e.target.value)} />
                </label>
                <ul className="fake-checkout-cards">
                  {data.cards.map((c) => (
                    <li key={c.number}>
                      <button type="button" className="link" onClick={() => setCard(spaced(c.number))}>
                        {spaced(c.number)}
                      </button>{" "}
                      <span className="muted">— {testCardNote(c.number, c.note)}</span>
                    </li>
                  ))}
                </ul>
                {error && (
                  <p className="notice" role="alert">
                    {error}
                  </p>
                )}
                <div className="row">
                  <a className="ghost" {...linkProps({ page: "billing", checkout: null })}>
                    скасувати
                  </a>
                  <button className="primary" type="submit" disabled={busy}>
                    {busy ? "оплачуємо…" : `оплатити ${formatPrice(data.amount, data.currency)}`}
                  </button>
                </div>
              </form>
            )}
          </>
        )}
      </div>
    </section>
  );
}
