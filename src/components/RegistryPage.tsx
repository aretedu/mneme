import { useEffect, useRef, useState } from "react";
import type { Api, PluginManifest } from "../lib/api";
import { invalidatePlugins } from "../lib/plugins";
import { navigate, type RegistrySection } from "../lib/route";
import { Icon } from "./Modal";
import { RegistryView } from "./RegistryView";
import { Segmented } from "./Segmented";

type Props = {
  api: Api;
  section: RegistrySection;
  query: string;
  onCopied: (deckId: string) => void;
};

export function RegistryPage({ api, section, query, onCopied }: Props) {
  const [draft, setDraft] = useState(query);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);

  useEffect(() => setDraft(query), [query]);
  useEffect(() => () => clearTimeout(timer.current), []);

  const search = (value: string) => {
    setDraft(value);
    clearTimeout(timer.current);
    timer.current = setTimeout(() => navigate({ page: "registry", section, q: value.trim() }, true), 300);
  };

  return (
    <section className="stack registry-page">
      <div className="page-head">
        <div className="page-title">
          <h1 className="section-title">Реєстр</h1>
          <p className="muted small">Набори й плагіни, якими поділилися інші</p>
        </div>
        <label className="search-box">
          <Icon name="search" size={16} />
          <input className="field search" placeholder="шукати набори й плагіни" value={draft} maxLength={100} onChange={(e) => search(e.target.value)} aria-label="пошук у реєстрі" />
        </label>
      </div>
      <Segmented
        label="розділи реєстру"
        className="deck-tabs"
        items={[
          { id: "decks", label: "набори" },
          { id: "plugins", label: "плагіни" },
        ]}
        active={section}
        onSelect={(next) => navigate({ page: "registry", section: next, q: query })}
      />
      {section === "decks" && <RegistryView api={api} query={query} onCopied={onCopied} />}
      {section === "plugins" && <PluginsSection api={api} query={query} />}
    </section>
  );
}

export function PluginsSection({ api, query, installedOnly }: { api: Api; query: string; installedOnly?: boolean }) {
  const [plugins, setPlugins] = useState<PluginManifest[] | null>(null);
  const [busy, setBusy] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    api.plugins
      .published(query)
      .then((list) => !cancelled && setPlugins(list))
      .catch((e) => !cancelled && setError(e instanceof Error ? e.message : String(e)));
    return () => {
      cancelled = true;
    };
  }, [api, query]);

  const toggle = async (p: PluginManifest) => {
    setBusy(p.id);
    setError(null);
    try {
      await api.plugins.setInstalled(p.id, !p.installed);
      invalidatePlugins();
      setPlugins((prev) => prev?.map((x) => (x.id === p.id ? { ...x, installed: !p.installed } : x)) ?? null);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(null);
    }
  };

  const shown = plugins?.filter((p) => !installedOnly || p.installed) ?? null;

  return (
    <div className="stack">
      {error && <p className="form-error">{error}</p>}
      {shown === null ? (
        <p className="empty">завантаження…</p>
      ) : shown.length === 0 ? (
        <p className="empty">{installedOnly ? "Немає встановлених плагінів." : "Плагінів за цим запитом немає."}</p>
      ) : (
        <ul className="registry-grid">
          {shown.map((p) => (
            <li key={p.id} className="registry-card">
              <div className="registry-card-head">
                <strong>{p.name}</strong>
                {p.installed && <span className="chip-tag">встановлено</span>}
              </div>
              <p className="muted small">{p.description}</p>
              <p className="meta">
                <span>{p.author}</span>
                <span>v{p.version}</span>
                <span>{p.placements.map((x) => (x === "inline" ? "у тексті" : "блоком")).join(", ")}</span>
                {p.builtin && <span>вбудований</span>}
              </p>
              <div className="row">
                <button className={p.installed ? "ghost" : "primary"} disabled={busy === p.id} onClick={() => void toggle(p)}>
                  {busy === p.id ? "…" : p.installed ? "прибрати" : "додати собі"}
                </button>
              </div>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
