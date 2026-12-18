import { useEffect, useState } from "react";
import type { Algorithm, Api, Deck, ReviewSettings } from "../lib/api";
import { ALGORITHMS, algorithmLabel } from "../lib/review";

type Props = { api: Api; deck: Deck };

export function ReviewSettingsPanel({ api, deck }: Props) {
  const [settings, setSettings] = useState<ReviewSettings | null>(null);
  const [algorithm, setAlgorithm] = useState<Algorithm>("auto");
  const [retire, setRetire] = useState(false);
  const [retireAfter, setRetireAfter] = useState(5);
  const [retention, setRetention] = useState(90);
  const [busy, setBusy] = useState(false);
  const [saved, setSaved] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const apply = (s: ReviewSettings) => {
    setSettings(s);
    setAlgorithm(s.algorithm);
    setRetire(s.retireAfter > 0);
    setRetireAfter(s.retireAfter > 0 ? s.retireAfter : 5);
    setRetention(Math.round(s.retention * 100));
  };

  useEffect(() => {
    let cancelled = false;
    api.review
      .settings(deck.id)
      .then((s) => !cancelled && apply(s))
      .catch((e: unknown) => !cancelled && setError(e instanceof Error ? e.message : String(e)));
    return () => {
      cancelled = true;
    };
  }, [api, deck.id]);

  if (!settings) return error ? <p className="form-error">{error}</p> : <p className="muted">завантаження…</p>;

  const effective = algorithm === "auto" ? settings.effective : algorithm;
  const options = ALGORITHMS.filter((a) => settings.algorithms.includes(a.id));

  const save = async () => {
    setBusy(true);
    setError(null);
    setSaved(false);
    try {
      apply(await api.review.saveSettings(deck.id, { algorithm, retireAfter: retire ? retireAfter : 0, retention: retention / 100 }));
      setSaved(true);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <form
      className="stack review-settings"
      onSubmit={(e) => {
        e.preventDefault();
        void save();
      }}
    >
      <fieldset className="algorithm-choice">
        <legend>алгоритм повторення</legend>
        {options.map((a) => (
          <label key={a.id} className={algorithm === a.id ? "algorithm active" : "algorithm"}>
            <input type="radio" name="algorithm" value={a.id} checked={algorithm === a.id} onChange={() => setAlgorithm(a.id)} />
            <span className="algorithm-name">
              {a.label}
              {a.id === "auto" && settings.algorithm === "auto" && <span className="muted"> · зараз {algorithmLabel(settings.effective)}</span>}
            </span>
            <span className="algorithm-hint">{a.hint}</span>
          </label>
        ))}
      </fieldset>

      {effective === "fsrs" && (
        <label className="range-field">
          <span>
            бажана ймовірність згадати: <strong>{retention}%</strong>
          </span>
          <input type="range" min={70} max={97} step={1} value={retention} onChange={(e) => setRetention(Number(e.target.value))} />
          <span className="muted small">вище — частіші повторення, нижче — рідші, але більше забуватиметься</span>
        </label>
      )}

      <div className="retire-field">
        <label className="check">
          <input type="checkbox" checked={retire} onChange={(e) => setRetire(e.target.checked)} />
          <span>вважати картку вивченою після кількох «знаю» поспіль</span>
        </label>
        {retire && (
          <label className="inline-number">
            <span>скільки разів</span>
            <input className="field compact" type="number" min={1} max={20} value={retireAfter} onChange={(e) => setRetireAfter(Math.min(20, Math.max(1, Number(e.target.value) || 1)))} />
          </label>
        )}
        <p className="muted small">
          Вивчені картки повертаються в повторення зрідка: ті, яких не бачили понад місяць, по кілька на день. «не знаю» на такій картці повертає її в звичайне повторення.
        </p>
      </div>

      {error && <p className="form-error">{error}</p>}
      <div className="form-actions">
        <button className="primary" type="submit" disabled={busy}>
          {busy ? "збереження…" : "зберегти"}
        </button>
        {saved && <span className="muted small">збережено</span>}
        {!settings.custom && <span className="muted small">для цього набору діють загальні налаштування</span>}
      </div>
    </form>
  );
}
