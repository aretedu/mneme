import { useEffect, useState, type ReactNode } from "react";
import type { Api, Deck, DriveUsage, Stats, User } from "../lib/api";
import { formatBytes, usageShare } from "../lib/library";
import { linkProps, type Route } from "../lib/route";
import { Icon, type IconName } from "./Modal";

type Props = {
  api: Api;
  user: User;
  decks: Deck[];
};

const SOON: { title: string; text: string; icon: IconName }[] = [
  { title: "Числа", text: "Запам'ятовування довгих чисел, дат і телефонів через образи та системи кодування.", icon: "search" },
  { title: "Обличчя та імена", text: "Тренування асоціацій між обличчями, іменами та фактами про людей.", icon: "deck" },
  { title: "Палац пам'яті", text: "Розміщення інформації в знайомих місцях і прогулянка маршрутом, щоб згадати.", icon: "folder" },
  { title: "Щоденний виклик", text: "Коротке завдання на кожен день і серія днів поспіль.", icon: "play" },
];

function greeting(name: string): string {
  const hour = new Date().getHours();
  const first = name.split(" ")[0] || name;
  if (hour < 5) return `Добраніч, ${first}`;
  if (hour < 12) return `Добрий ранок, ${first}`;
  if (hour < 18) return `Добрий день, ${first}`;
  return `Добрий вечір, ${first}`;
}

export function HomePage({ api, user, decks }: Props) {
  const [stats, setStats] = useState<Stats | null>(null);
  const [usage, setUsage] = useState<DriveUsage | null>(null);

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

  const recent = decks
    .slice()
    .sort((a, b) => b.updatedAt.localeCompare(a.updatedAt))
    .slice(0, 4);
  const week = stats?.days.reduce((sum, d) => sum + d.reviews, 0) ?? 0;

  return (
    <section className="home">
      <h1 className="home-greeting">{greeting(user.displayName)}</h1>

      <div className="home-grid">
        <article className="home-panel home-cards">
          <div className="home-panel-head">
            <span className="home-icon">
              <Icon name="deck" size={22} />
            </span>
            <div>
              <h2>Картки</h2>
              <p className="muted small">Інтервальні повторення з формулами, кодом і озвучкою.</p>
            </div>
          </div>
          <dl className="home-stats">
            <Stat label="колод" value={decks.length} />
            <Stat label="повторено сьогодні" value={stats?.today.reviews ?? "—"} />
            <Stat label="за тиждень" value={stats ? week : "—"} />
            <Stat label="точність" value={stats?.retention == null ? "—" : `${Math.round(stats.retention * 100)}%`} />
          </dl>
          {recent.length > 0 && (
            <ul className="home-recent">
              {recent.map((d) => (
                <li key={d.id}>
                  <a {...linkProps({ page: "deck", deck: d.id, tab: "cards" })}>
                    <Icon name="deck" size={16} />
                    <span>{d.name}</span>
                  </a>
                  <a className="link" {...linkProps({ page: "deck", deck: d.id, tab: "review" })}>
                    повторити
                  </a>
                </li>
              ))}
            </ul>
          )}
          <div className="row">
            <PanelLink route={{ page: "decks", folder: null }} primary>
              {decks.length ? "до колод" : "створити першу колоду"}
            </PanelLink>
          </div>
        </article>

        <article className="home-panel">
          <div className="home-panel-head">
            <span className="home-icon">
              <Icon name="folder" size={22} />
            </span>
            <div>
              <h2>Бібліотека</h2>
              <p className="muted small">Фото, озвучка, персонажі й плагіни.</p>
            </div>
          </div>
          {usage && (
            <div className="usage">
              <div className="usage-numbers">
                <span className="usage-used small-used">{formatBytes(usage.usedBytes)}</span>
                <span className="muted small">з {formatBytes(usage.quotaBytes)}</span>
              </div>
              <div className="usage-track">
                <div className="usage-fill" style={{ width: `${Math.max(usageShare(usage.usedBytes, usage.quotaBytes) * 100, usage.usedBytes > 0 ? 1 : 0)}%` }} />
              </div>
            </div>
          )}
          <div className="row">
            <PanelLink route={{ page: "library", section: "files" }}>відкрити</PanelLink>
          </div>
        </article>

        <article className="home-panel">
          <div className="home-panel-head">
            <span className="home-icon">
              <Icon name="search" size={22} />
            </span>
            <div>
              <h2>Реєстр</h2>
              <p className="muted small">Готові колоди, плагіни й персонажі від інших.</p>
            </div>
          </div>
          <div className="row">
            <PanelLink route={{ page: "registry", section: "decks", q: "" }}>переглянути</PanelLink>
          </div>
        </article>

        <article className="home-panel">
          <div className="home-panel-head">
            <span className="home-icon">
              <Icon name="settings" size={22} />
            </span>
            <div>
              <h2>ШІ-агенти</h2>
              <p className="muted small">Claude, ChatGPT чи Cursor працюють з колодами через MCP, а навичка SKILL.md вчить будь-який чат формату mneme.</p>
            </div>
          </div>
          <div className="row">
            <PanelLink route={{ page: "agents" }}>підключити</PanelLink>
          </div>
        </article>

        {SOON.map((s) => (
          <article key={s.title} className="home-panel soon" aria-disabled="true">
            <div className="home-panel-head">
              <span className="home-icon">
                <Icon name={s.icon} size={22} />
              </span>
              <div>
                <h2>{s.title}</h2>
                <p className="muted small">{s.text}</p>
              </div>
            </div>
            <span className="soon-badge">незабаром</span>
          </article>
        ))}
      </div>
    </section>
  );
}

function Stat({ label, value }: { label: string; value: ReactNode }) {
  return (
    <div className="home-stat">
      <dt>{label}</dt>
      <dd>{value}</dd>
    </div>
  );
}

function PanelLink({ route, primary, children }: { route: Route; primary?: boolean; children: ReactNode }) {
  return (
    <a className={primary ? "primary panel-link" : "ghost panel-link"} {...linkProps(route)}>
      {children}
      <Icon name="chevron" size={16} />
    </a>
  );
}
