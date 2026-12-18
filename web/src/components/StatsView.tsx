import { useEffect, useState } from "react";
import type { Api, DayStats, Stats } from "../lib/api";
import { dayLabel, niceMax, percent, ticks } from "../lib/stats";

const DAYS = 30;

type Props = {
  api: Api;
  deckId: string;
  deckName: string;
  onError: (error: unknown) => void;
};

export function StatsView({ api, deckId, deckName, onError }: Props) {
  const [scope, setScope] = useState<"deck" | "all">("deck");
  const [stats, setStats] = useState<Stats | null>(null);

  useEffect(() => {
    let cancelled = false;
    setStats(null);
    api.review
      .stats(scope === "deck" ? deckId : null, DAYS)
      .then((s) => {
        if (!cancelled) setStats(s);
      })
      .catch((e: unknown) => {
        if (!cancelled) onError(e);
      });
    return () => {
      cancelled = true;
    };
  }, [api, deckId, scope, onError]);

  return (
    <section className="stack">
      <div className="scope" role="radiogroup" aria-label="обсяг статистики">
        <button
          role="radio"
          aria-checked={scope === "deck"}
          className={scope === "deck" ? "scope-option active" : "scope-option"}
          onClick={() => setScope("deck")}
          title={deckName}
        >
          цей набір
        </button>
        <button
          role="radio"
          aria-checked={scope === "all"}
          className={scope === "all" ? "scope-option active" : "scope-option"}
          onClick={() => setScope("all")}
        >
          усі набори
        </button>
      </div>

      {!stats ? (
        <p className="empty">завантаження…</p>
      ) : (
        <>
          <div className="tiles">
            <Tile label="повторено сьогодні" value={String(stats.today.reviews)} />
            <Tile label="вперше сьогодні" value={String(stats.today.newCards)} />
            <Tile label={`утримання за ${DAYS} днів`} value={percent(stats.retention)} />
          </div>
          <ReviewsChart days={stats.days} />
        </>
      )}
    </section>
  );
}

function Tile({ label, value }: { label: string; value: string }) {
  return (
    <div className="tile">
      <span className="tile-label">{label}</span>
      <span className="tile-value">
        {value.endsWith("%") ? (
          <>
            {value.slice(0, -1)}
            <span className="tile-unit">%</span>
          </>
        ) : (
          value
        )}
      </span>
    </div>
  );
}

function ReviewsChart({ days }: { days: DayStats[] }) {
  const [active, setActive] = useState<number | null>(null);
  const peak = Math.max(0, ...days.map((d) => d.reviews));
  const max = niceMax(peak);
  const total = days.reduce((sum, d) => sum + d.reviews, 0);
  const current = active === null ? null : days[active];
  const middle = Math.floor((days.length - 1) / 2);

  return (
    <figure className="chart">
      <figcaption className="chart-title">
        <span>повторення по днях</span>
        <span className="muted" aria-live="polite">
          {current
            ? `${dayLabel(current.date)}: ${current.reviews}, знову ${current.again}, вперше ${current.newCards}`
            : `всього ${total}`}
        </span>
      </figcaption>

      <div className="plot" onMouseLeave={() => setActive(null)}>
        <div className="grid" aria-hidden>
          {ticks(peak).map((tick) => (
            <div key={tick} className="gridline" style={{ bottom: `${(tick / max) * 100}%` }}>
              <span>{tick}</span>
            </div>
          ))}
        </div>
        <div className="columns">
          {days.map((day, i) => (
            <button
              key={day.date}
              className={i === active ? "slot active" : "slot"}
              onMouseEnter={() => setActive(i)}
              onFocus={() => setActive(i)}
              onBlur={() => setActive(null)}
              aria-label={`${dayLabel(day.date)}: повторень ${day.reviews}, знову ${day.again}, вперше ${day.newCards}`}
            >
              {day.reviews > 0 && <span className="bar" style={{ height: `${(day.reviews / max) * 100}%` }} />}
            </button>
          ))}
        </div>
      </div>

      <div className="axis" aria-hidden>
        <span>{days[0] && dayLabel(days[0].date)}</span>
        <span>{days[middle] && dayLabel(days[middle].date)}</span>
        <span>{days[days.length - 1] && dayLabel(days[days.length - 1]!.date)}</span>
      </div>

      <details className="table-view">
        <summary>таблиця</summary>
        <table>
          <thead>
            <tr>
              <th>день</th>
              <th>повторень</th>
              <th>знову</th>
              <th>вперше</th>
            </tr>
          </thead>
          <tbody>
            {days
              .filter((d) => d.reviews > 0)
              .reverse()
              .map((d) => (
                <tr key={d.date}>
                  <td>{dayLabel(d.date)}</td>
                  <td>{d.reviews}</td>
                  <td>{d.again}</td>
                  <td>{d.newCards}</td>
                </tr>
              ))}
          </tbody>
        </table>
      </details>
    </figure>
  );
}
