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

const SOON: { title: string; text?: string; icon: IconName }[] = [
  { title: "Вірші", icon: "poem" },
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
              <p className="muted small">Інтервальні повторення з формулами, кодом і аудіоуроками.</p>
            </div>
          </div>
          <dl className="home-stats">
            <Stat label="наборів" value={decks.length} />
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
              {decks.length ? "до карток" : "створити перший набір"}
            </PanelLink>
          </div>
        </article>

      </div>

      <nav className="home-links" aria-label="ще в mneme">
        <a className="home-link" {...linkProps({ page: "library", section: "files" })}>
          <span className="home-icon">
            <Icon name="folder" size={20} />
          </span>
          <span className="home-link-text">
            <span className="home-link-title">Бібліотека</span>
            <span className="muted small">{usage ? `${formatBytes(usage.usedBytes)} з ${formatBytes(usage.quotaBytes)}` : "Фото, озвучка, персонажі й плагіни"}</span>
            {usage && (
              <span className="usage-track">
                <span className="usage-fill" style={{ width: `${Math.max(usageShare(usage.usedBytes, usage.quotaBytes) * 100, usage.usedBytes > 0 ? 1 : 0)}%` }} />
              </span>
            )}
          </span>
          <Icon name="chevron" size={16} />
        </a>
        <a className="home-link" {...linkProps({ page: "registry", section: "decks", q: "" })}>
          <span className="home-icon">
            <Icon name="search" size={20} />
          </span>
          <span className="home-link-text">
            <span className="home-link-title">Реєстр</span>
            <span className="muted small">Готові набори, плагіни й персонажі від інших</span>
          </span>
          <Icon name="chevron" size={16} />
        </a>
        <a className="home-link" {...linkProps({ page: "agents" })}>
          <span className="home-icon">
            <Icon name="spark" size={20} />
          </span>
          <span className="home-link-text">
            <span className="home-link-title">ШІ</span>
            <span className="muted small">Claude, ChatGPT чи Cursor працюють з наборами карток через MCP</span>
          </span>
          <Icon name="chevron" size={16} />
        </a>
      </nav>

      <section className="home-soon" aria-labelledby="home-soon-title">
        <h2 id="home-soon-title">Незабаром</h2>
        <ul>
          {SOON.map((item) => (
            <li key={item.title}>
              <Icon name={item.icon} size={16} />
              <span>
                <strong>{item.title}</strong>
                {item.text && <span className="muted small">{item.text}</span>}
              </span>
            </li>
          ))}
        </ul>
      </section>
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
