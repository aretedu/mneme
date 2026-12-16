import { useEffect, useMemo, useState } from "react";
import "../home.css";
import type { Api, Deck, DriveUsage, Stats, User } from "../lib/api";
import { formatBytes, usageShare } from "../lib/library";
import { linkProps } from "../lib/route";
import { Icon, type IconName } from "./Modal";

type Props = {
  api: Api;
  user: User;
  decks: Deck[];
  loading: boolean;
  error: string | null;
  onRetry: () => void;
};

type Counts = { due: number; fresh: number };

const SHOWN = 6;

const SOON: { title: string; text?: string; icon: IconName }[] = [
  { title: "Вірші", text: "Вивчення віршів напам'ять строфа за строфою.", icon: "poem" },
  { title: "Числа", text: "Довгі числа, дати й телефони через образи та системи кодування.", icon: "search" },
  { title: "Обличчя та імена", text: "Асоціації між обличчями, іменами та фактами про людей.", icon: "deck" },
  { title: "Палац пам'яті", text: "Розміщення інформації в знайомих місцях і прогулянка маршрутом.", icon: "folder" },
  { title: "Щоденний виклик", text: "Коротке завдання на кожен день і серія днів поспіль.", icon: "play" },
];

function plural(n: number, one: string, few: string, many: string): string {
  const tens = n % 100;
  const units = n % 10;
  if (units === 1 && tens !== 11) return one;
  if (units >= 2 && units <= 4 && (tens < 12 || tens > 14)) return few;
  return many;
}

function deckStatus(c: Counts): string {
  const due = c.due > 0 ? `${c.due} до повторення` : "";
  const fresh = c.fresh > 0 ? `${c.fresh} ${plural(c.fresh, "нова", "нові", "нових")}` : "";
  if (due && fresh) return `${due}, ${fresh}`;
  return due || fresh || "усе повторено";
}

function greeting(name: string): string {
  const hour = new Date().getHours();
  const first = name.split(" ")[0] || name;
  if (hour < 5) return `Добраніч, ${first}`;
  if (hour < 12) return `Добрий ранок, ${first}`;
  if (hour < 18) return `Добрий день, ${first}`;
  return `Добрий вечір, ${first}`;
}

function lead(total: number, partial: boolean, due: number, fresh: number): string {
  if (total === 0) return "Створи перший набір або візьми готовий у реєстрі.";
  const where = partial ? "В останніх наборах " : "";
  if (due > 0) {
    const rest = fresh > 0 ? `, ще ${fresh} ${plural(fresh, "нова", "нові", "нових")} на сьогодні` : "";
    return `${where}${due} ${plural(due, "картка чекає", "картки чекають", "карток чекають")} на повторення${rest}.`;
  }
  if (fresh > 0) return `Повторень на сьогодні немає. Можна вивчити ${fresh} ${plural(fresh, "нову картку", "нові картки", "нових карток")}.`;
  return "На сьогодні все повторено. Додай картки або візьми набір у реєстрі.";
}

const weekday = new Intl.DateTimeFormat("uk-UA", { weekday: "short" });

function dayName(date: string): string {
  return weekday.format(new Date(`${date}T12:00:00`));
}

export function HomePage({ api, user, decks, loading, error, onRetry }: Props) {
  const [stats, setStats] = useState<Stats | null>(null);
  const [usage, setUsage] = useState<DriveUsage | null>(null);
  const [counts, setCounts] = useState<Record<string, Counts> | null>(null);

  useEffect(() => {
    let cancelled = false;
    api.review
      .stats(null, 7)
      .then((s) => !cancelled && setStats(s))
      .catch(() => undefined);
    api.drive
      .usage()
      .then((u) => !cancelled && setUsage(u))
      .catch(() => undefined);
    return () => {
      cancelled = true;
    };
  }, [api]);

  const shown = useMemo(
    () =>
      decks
        .slice()
        .sort((a, b) => b.updatedAt.localeCompare(a.updatedAt))
        .slice(0, SHOWN),
    [decks],
  );
  const shownKey = shown.map((d) => d.id).join(",");

  useEffect(() => {
    let cancelled = false;
    const ids = shownKey ? shownKey.split(",") : [];
    void Promise.allSettled(ids.map((id) => api.review.queue(id, 1))).then((results) => {
      if (cancelled) return;
      const next: Record<string, Counts> = {};
      results.forEach((r, i) => {
        if (r.status === "fulfilled") next[ids[i]!] = { due: r.value.due, fresh: r.value.new };
      });
      setCounts(next);
    });
    return () => {
      cancelled = true;
    };
  }, [api, shownKey]);

  const due = shown.reduce((sum, d) => sum + (counts?.[d.id]?.due ?? 0), 0);
  const fresh = shown.reduce((sum, d) => sum + (counts?.[d.id]?.fresh ?? 0), 0);
  const target = shown
    .slice()
    .sort((a, b) => (counts?.[b.id]?.due ?? 0) - (counts?.[a.id]?.due ?? 0) || (counts?.[b.id]?.fresh ?? 0) - (counts?.[a.id]?.fresh ?? 0))[0];
  const ready = !loading && (decks.length === 0 || counts !== null);
  const week = stats?.days.reduce((sum, d) => sum + d.reviews, 0) ?? 0;
  const peak = Math.max(1, ...(stats?.days.map((d) => d.reviews) ?? [0]));

  return (
    <div className="hub">
      <section className="hub-hero">
        <h1>{greeting(user.displayName)}</h1>
        <p className="hub-lead">{ready ? lead(decks.length, decks.length > shown.length, due, fresh) : " "}</p>
        <div className="hub-actions">
          {decks.length > 0 ? (
            <>
              <a className="ghost large" {...linkProps({ page: "decks", folder: null })}>
                Усі набори
              </a>
              <a className="primary large" {...linkProps(target ? { page: "deck", deck: target.id, tab: "review" } : { page: "decks", folder: null })}>
                Почати повторення
              </a>
            </>
          ) : (
            <>
              <a className="ghost large" {...linkProps({ page: "registry", section: "decks", q: "" })}>
                Відкрити реєстр
              </a>
              <a className="primary large" {...linkProps({ page: "decks", folder: null })}>
                Створити набір
              </a>
            </>
          )}
        </div>
      </section>

      <div className="hub-main">
        {error && (
          <div className="hub-error" role="alert">
            <span>{error}</span>
            <button className="link" onClick={onRetry}>
              ще раз
            </button>
          </div>
        )}

        <div className="hub-board">
          <section className="hub-stage" aria-labelledby="hub-decks-title">
            <div className="hub-stage-head">
              <h2 id="hub-decks-title">Останні набори</h2>
              <a className="link" {...linkProps({ page: "decks", folder: null })}>
                усі набори
              </a>
            </div>
            {loading ? (
              <p className="hub-quiet">завантаження…</p>
            ) : shown.length === 0 ? (
              <div className="hub-frag hub-empty">
                <strong>Наборів ще немає</strong>
                <span>Набір — це картки на одну тему з власним розкладом повторень.</span>
                <a className="primary" {...linkProps({ page: "decks", folder: null })}>
                  Створити набір
                </a>
              </div>
            ) : (
              <ul className="hub-decks">
                {shown.map((d) => {
                  const c = counts?.[d.id];
                  return (
                    <li key={d.id} className="hub-frag hub-deck">
                      <a className="hub-deck-link" {...linkProps({ page: "deck", deck: d.id, tab: "cards" })}>
                        <span className="hub-deck-name">{d.name}</span>
                        <span className="hub-deck-text">{d.description || (d.visibility === "public" ? "публічний набір" : "набір")}</span>
                      </a>
                      <div className="hub-deck-foot">
                        <span className="hub-deck-status">{c ? deckStatus(c) : " "}</span>
                        <a
                          className="hub-play"
                          {...linkProps({ page: "deck", deck: d.id, tab: "review" })}
                          aria-label={`повторити ${d.name}`}
                          title="повторити"
                        >
                          <Icon name="play" size={16} />
                        </a>
                      </div>
                    </li>
                  );
                })}
              </ul>
            )}
          </section>

          <section className="hub-stage hub-side" aria-label="прогрес і бібліотека">
            <div className="hub-frag hub-progress">
              <div className="hub-frag-head">
                <h2>Сьогодні</h2>
                <a className="hub-text-link" {...linkProps(target ? { page: "deck", deck: target.id, tab: "stats" } : { page: "decks", folder: null })}>
                  статистика
                </a>
              </div>
              <p className="hub-today">
                <span className="hub-big">{stats ? stats.today.reviews : "—"}</span>
                <span>{stats ? plural(stats.today.reviews, "повторення", "повторення", "повторень") : "повторень"}</span>
              </p>
              <ol className="hub-week" aria-label="повторення за 7 днів">
                {(stats?.days ?? []).map((d) => (
                  <li key={d.date} className={d.date === stats?.today.date ? "hub-day today" : "hub-day"} title={`${dayName(d.date)}: ${d.reviews}`}>
                    <span className="hub-day-track">
                      <span className={d.reviews > 0 ? "hub-day-bar on" : "hub-day-bar"} style={{ height: `${Math.max((d.reviews / peak) * 100, 6)}%` }} />
                    </span>
                    <span className="hub-day-name">{dayName(d.date)}</span>
                  </li>
                ))}
              </ol>
              <dl className="hub-facts">
                <div>
                  <dt>за тиждень</dt>
                  <dd>{stats ? week : "—"}</dd>
                </div>
                <div>
                  <dt>точність</dt>
                  <dd>{stats?.retention == null ? "—" : `${Math.round(stats.retention * 100)}%`}</dd>
                </div>
                <div>
                  <dt>наборів</dt>
                  <dd>{decks.length}</dd>
                </div>
              </dl>
            </div>

            <a className="hub-frag hub-library" {...linkProps({ page: "library", section: "files" })}>
              <span className="hub-frag-head">
                <span className="hub-frag-title">Бібліотека</span>
                <Icon name="chevron" size={16} />
              </span>
              <span className="hub-library-used">{usage ? `${formatBytes(usage.usedBytes)} з ${formatBytes(usage.quotaBytes)}` : "фото карток"}</span>
              <span className="hub-meter">
                <span style={{ width: `${usage ? Math.max(usageShare(usage.usedBytes, usage.quotaBytes) * 100, usage.usedBytes > 0 ? 2 : 0) : 0}%` }} />
              </span>
            </a>
          </section>
        </div>

        <section className="hub-caps" aria-label="ще в mneme">
          <a className="hub-cap" {...linkProps({ page: "registry", section: "decks", q: "" })}>
            <span className="hub-cap-stage" aria-hidden>
              <span className="hub-scene-card back">
                <span className="hub-line w70" />
                <span className="hub-line w45" />
              </span>
              <span className="hub-scene-card front">
                <span className="hub-scene-label">Публічний набір</span>
                <span className="hub-line w80" />
                <span className="hub-line w55" />
                <span className="hub-scene-pill">копіювати</span>
              </span>
            </span>
            <span className="hub-cap-title">Скопіюй готовий набір</span>
            <span className="hub-cap-text">Публічні набори й плагіни від інших. Копія стає твоєю і не залежить від оригіналу.</span>
          </a>

          <a className="hub-cap" {...linkProps({ page: "agents" })}>
            <span className="hub-cap-stage hub-agents" aria-hidden>
              <svg className="hub-wires" viewBox="0 0 100 100" preserveAspectRatio="none">
                <path d="M34 24 C 52 24, 52 50, 66 50" />
                <path d="M34 50 L 66 50" />
                <path d="M34 76 C 52 76, 52 50, 66 50" />
              </svg>
              <span className="hub-agent a1">Claude</span>
              <span className="hub-agent a2">ChatGPT</span>
              <span className="hub-agent a3">Cursor</span>
              <span className="hub-node">
                <span className="emblem big">
                  <Icon name="deck" size={22} />
                </span>
                <span className="hub-scene-label">MCP</span>
              </span>
            </span>
            <span className="hub-cap-title">Підключи ШІ-агента</span>
            <span className="hub-cap-text">Claude, ChatGPT чи Cursor читають і змінюють твої набори через MCP.</span>
          </a>

          <a className="hub-cap" {...linkProps({ page: "assistant" })}>
            <span className="hub-cap-stage hub-chat" aria-hidden>
              <span className="hub-bubble">Додай 10 карток про столиці Європи</span>
              <span className="hub-scene-card reply">
                <span className="hub-line w80" />
                <span className="hub-line w60" />
                <span className="hub-scene-chip">+10 карток</span>
              </span>
            </span>
            <span className="hub-cap-title">Попроси асистента</span>
            <span className="hub-cap-text">Створить набір, додасть чи виправить картки за твоїм проханням.</span>
          </a>
        </section>

        <section className="hub-soon" aria-labelledby="hub-soon-title">
          <h2 id="hub-soon-title">Незабаром</h2>
          <ul>
            {SOON.map((item) => (
              <li key={item.title}>
                <span className="hub-soon-icon">
                  <Icon name={item.icon} size={16} />
                </span>
                <strong>{item.title}</strong>
                {item.text && <span>{item.text}</span>}
              </li>
            ))}
          </ul>
        </section>
      </div>
    </div>
  );
}
