import { useEffect, useRef, useState } from "react";
import type { Api, Author, Character, PluginManifest, Voice } from "../lib/api";
import { invalidatePlugins } from "../lib/plugins";
import { navigate, type RegistrySection } from "../lib/route";
import { Icon } from "./Modal";
import { loadVoices } from "../lib/voices";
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
          <p className="muted small">Набори, плагіни й персонажі, якими поділилися інші</p>
        </div>
        <label className="search-box">
          <Icon name="search" size={16} />
          <input className="field search" placeholder="шукати набори, плагіни, персонажів" value={draft} maxLength={100} onChange={(e) => search(e.target.value)} aria-label="пошук у реєстрі" />
        </label>
      </div>
      <Segmented
        label="розділи реєстру"
        className="deck-tabs"
        items={[
          { id: "decks", label: "набори" },
          { id: "plugins", label: "плагіни" },
          { id: "characters", label: "персонажі" },
        ]}
        active={section}
        onSelect={(next) => navigate({ page: "registry", section: next, q: query })}
      />
      {section === "decks" && <RegistryView api={api} query={query} onCopied={onCopied} />}
      {section === "plugins" && <PluginsSection api={api} query={query} />}
      {section === "characters" && <CharactersSection api={api} query={query} />}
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

const PAGE = 20;

function CharactersSection({ api, query }: { api: Api; query: string }) {
  const [characters, setCharacters] = useState<Character[] | null>(null);
  const [more, setMore] = useState(false);
  const [voices, setVoices] = useState<Voice[]>([]);
  const [authors, setAuthors] = useState<Record<string, Author>>({});
  const [busy, setBusy] = useState<string | null>(null);
  const [done, setDone] = useState<Set<string>>(new Set());
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    setCharacters(null);
    Promise.all([api.audio.publicCharacters(query, PAGE + 1, 0), loadVoices(api).catch(() => ({ voices: [], characters: [] }))])
      .then(async ([list, options]) => {
        if (cancelled) return;
        setCharacters(list.slice(0, PAGE));
        setMore(list.length > PAGE);
        setVoices(options.voices);
        const ids = [...new Set(list.flatMap((c) => [c.authorId, c.origin?.authorId]).filter((x): x is string => !!x))].slice(0, 50);
        if (ids.length) {
          const found = await api.registry.authors(ids).catch(() => []);
          if (!cancelled) setAuthors(Object.fromEntries(found.map((a) => [a.id, a])));
        }
      })
      .catch((e) => !cancelled && setError(e instanceof Error ? e.message : String(e)));
    return () => {
      cancelled = true;
    };
  }, [api, query]);

  const preview = async (c: Character) => {
    setBusy(`play:${c.id}`);
    try {
      const language = voices.find((v) => v.id === c.voice)?.language ?? "uk";
      const blob = await api.audio.preview({ text: language === "uk" ? `Привіт! Я ${c.name}.` : `Hello! I am ${c.name}.`, voice: `voice:${c.voice}`, params: c.params });
      const url = URL.createObjectURL(blob);
      const audio = new Audio(url);
      audio.onended = () => URL.revokeObjectURL(url);
      await audio.play();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(null);
    }
  };

  const copy = async (c: Character) => {
    setBusy(`copy:${c.id}`);
    setError(null);
    try {
      await api.audio.copyCharacter(c.id);
      loadVoices(api, true).catch(() => undefined);
      setDone((prev) => new Set(prev).add(c.id));
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(null);
    }
  };

  return (
    <div className="stack">
      {error && <p className="form-error">{error}</p>}
      {characters === null ? (
        <p className="empty">завантаження…</p>
      ) : characters.length === 0 ? (
        <p className="empty">{query ? "Персонажів за цим запитом немає." : "Поки що ніхто не опублікував персонажів."}</p>
      ) : (
        <ul className="registry-grid">
          {characters.map((c) => {
            const voice = voices.find((v) => v.id === c.voice);
            const author = c.authorId ? authors[c.authorId] : undefined;
            const original = c.origin ? authors[c.origin.authorId] : undefined;
            return (
              <li key={c.id} className="registry-card">
                <div className="registry-card-head">
                  <strong>{c.name}</strong>
                  <span className="muted small">копій: {c.copies}</span>
                </div>
                <p className="meta">
                  <span>{voice ? `${voice.name} · ${voice.language === "uk" ? "українська" : "англійська"}` : c.voice}</span>
                  <span>×{c.params.speed}</span>
                  <span>
                    {c.params.pitch > 0 ? "+" : ""}
                    {c.params.pitch} пт
                  </span>
                </p>
                <p className="muted small">
                  автор: {author?.displayName ?? "невідомий"}
                  {c.origin && ` · на основі персонажа ${original?.displayName ?? "іншого автора"}`}
                </p>
                <div className="row">
                  <button className="ghost" disabled={busy !== null} onClick={() => void preview(c)}>
                    <Icon name="play" size={14} /> {busy === `play:${c.id}` ? "…" : "прослухати"}
                  </button>
                  <button className="primary" disabled={busy !== null || done.has(c.id)} onClick={() => void copy(c)}>
                    {busy === `copy:${c.id}` ? "…" : done.has(c.id) ? "додано" : "додати собі"}
                  </button>
                </div>
              </li>
            );
          })}
        </ul>
      )}
      {more && (
        <button
          className="ghost"
          onClick={async () => {
            const page = await api.audio.publicCharacters(query, PAGE + 1, characters?.length ?? 0);
            setCharacters((prev) => [...(prev ?? []), ...page.slice(0, PAGE)]);
            setMore(page.length > PAGE);
          }}
        >
          ще
        </button>
      )}
    </div>
  );
}
