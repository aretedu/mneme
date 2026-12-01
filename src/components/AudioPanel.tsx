import { useCallback, useEffect, useRef, useState } from "react";
import type { Api, AudioJob, Character, Deck, LessonScript, LessonStep, Voice, VoiceParams } from "../lib/api";
import { loadVoices } from "../lib/voices";
import { plainText } from "../lib/content";
import { characterLanguage, dominantLanguage, languageName, mismatchWarning, voiceLanguage, type Language } from "../lib/voiceLanguage";
import { linkProps } from "../lib/route";

const POLL_MS = 2000;

type Preset = { id: string; label: string; steps: (pause: number) => LessonStep[] };

const PRESETS: Preset[] = [
  { id: "qa", label: "питання → пауза → відповідь", steps: (p) => [{ say: "front" }, { pause: p }, { say: "back" }] },
  { id: "qqa", label: "питання двічі → пауза → відповідь", steps: (p) => [{ say: "front", repeat: 2 }, { pause: p }, { say: "back" }] },
  { id: "qaa", label: "питання → пауза → відповідь двічі", steps: (p) => [{ say: "front" }, { pause: p }, { say: "back", repeat: 2 }] },
  { id: "aq", label: "відповідь → пауза → питання", steps: (p) => [{ say: "back" }, { pause: p }, { say: "front" }] },
  { id: "a", label: "лише відповіді", steps: () => [{ say: "back" }] },
];

const STATUS: Record<AudioJob["status"], string> = {
  queued: "у черзі",
  running: "генерується",
  done: "готово",
  failed: "помилка",
  canceled: "скасовано",
};

export const DEFAULT_PARAMS: VoiceParams = { speed: 1, pitch: 0, pause: 0.35, expressiveness: 0.5 };

type Props = {
  api: Api;
  deck: Deck;
  embedded?: boolean;
  onClose?: () => void;
};

export function AudioPanel({ api, deck, embedded, onClose }: Props) {
  const [jobs, setJobs] = useState<AudioJob[]>([]);
  const [error, setError] = useState<string | null>(null);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);

  const refresh = useCallback(async () => {
    try {
      const list = await api.audio.jobs();
      setJobs(list.filter((j) => j.deckId === deck.id));
      clearTimeout(timer.current);
      if (list.some((j) => j.status === "queued" || j.status === "running")) {
        timer.current = setTimeout(() => void refresh(), POLL_MS);
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  }, [api, deck.id]);

  useEffect(() => {
    void refresh();
    return () => clearTimeout(timer.current);
  }, [refresh]);

  const run = async (start: () => Promise<AudioJob>) => {
    setError(null);
    try {
      await start();
      await refresh();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  };

  return (
    <section className="stack audio-panel">
      {!embedded && (
        <div className="list-head">
          <h2 className="section-title">{deck.name}</h2>
          <button className="link" onClick={onClose}>
            закрити
          </button>
        </div>
      )}
      {error && <p className="form-error">{error}</p>}
      <LessonForm api={api} deck={deck} onStart={(script) => run(() => api.audio.lesson(deck.id, script))} />
      <JobList
        jobs={jobs}
        onRemove={(id) => run(async () => {
          await api.audio.removeJob(id);
          return jobs.find((j) => j.id === id)!;
        })}
        onRebuild={(id, exclude) => run(() => api.audio.rebuild(id, exclude))}
      />
      <p className="muted small">
        Персонажів можна створити й налаштувати в <a {...linkProps({ page: "library", section: "characters" })}>бібліотеці</a> або взяти з{" "}
        <a {...linkProps({ page: "registry", section: "characters", q: "" })}>реєстру</a>.
      </p>
    </section>
  );
}

function LessonForm({ api, deck, onStart }: { api: Api; deck: Deck; onStart: (script: LessonScript) => Promise<void> }) {
  const [title, setTitle] = useState(deck.name);
  const [order, setOrder] = useState<LessonScript["order"]>("deck");
  const [preset, setPreset] = useState(PRESETS[0]!.id);
  const [pause, setPause] = useState(2);
  const [repeat, setRepeat] = useState(1);
  const [gap, setGap] = useState(1.5);
  const [limit, setLimit] = useState(0);
  const [front, setFront] = useState("");
  const [back, setBack] = useState("");
  const [split, setSplit] = useState(false);
  const [busy, setBusy] = useState(false);

  const steps = PRESETS.find((p) => p.id === preset)!.steps(pause);
  const [sides, setSides] = useState<{ front: Language | null; back: Language | null }>({ front: null, back: null });
  const [catalog, setCatalog] = useState<{ voices: Voice[]; characters: Character[] }>({ voices: [], characters: [] });

  useEffect(() => {
    let cancelled = false;
    api.cards
      .list(deck.id)
      .then((cards) => {
        if (cancelled) return;
        setSides({ front: dominantLanguage(cards.map((c) => plainText(c.front))), back: dominantLanguage(cards.map((c) => plainText(c.back))) });
      })
      .catch(() => undefined);
    loadVoices(api)
      .then((o) => !cancelled && setCatalog(o))
      .catch(() => undefined);
    return () => {
      cancelled = true;
    };
  }, [api, deck.id]);

  const who = (value: string) => {
    const c = catalog.characters.find((x) => `character:${x.id}` === value);
    return c ? `персонаж «${c.name}»` : "голос";
  };
  const answers = split ? back : front;
  const warnings = [
    mismatchWarning("Питання", sides.front, voiceLanguage(front, catalog.voices, catalog.characters), who(front)),
    mismatchWarning("Відповіді", sides.back, voiceLanguage(answers, catalog.voices, catalog.characters), who(answers)),
  ].filter((w): w is string => w !== null);
  const bilingual = sides.front && sides.back && sides.front !== sides.back && !split;

  return (
    <div className="panel">
      <strong>Аудіоурок</strong>
      <p className="muted small">Один файл для прослуховування без екрана: персонаж читає картки за сценарієм, з паузами й повторами. Файл з'явиться в бібліотеці.</p>
      <div className="audio-grid">
        <label className="small">
          назва
          <input className="field compact" value={title} maxLength={120} onChange={(e) => setTitle(e.target.value)} />
        </label>
        <label className="small">
          сценарій картки
          <select className="field compact" value={preset} onChange={(e) => setPreset(e.target.value)}>
            {PRESETS.map((p) => (
              <option key={p.id} value={p.id}>
                {p.label}
              </option>
            ))}
          </select>
        </label>
        <label className="small">
          порядок
          <select className="field compact" value={order} onChange={(e) => setOrder(e.target.value as LessonScript["order"])}>
            <option value="deck">як у наборі</option>
            <option value="shuffle">перемішати</option>
            <option value="reverse">з кінця</option>
          </select>
        </label>
        <NumberField label="пауза для відповіді, с" value={pause} min={0.5} max={10} step={0.5} onChange={setPause} />
        <NumberField label="повторити урок, разів" value={repeat} min={1} max={5} step={1} onChange={setRepeat} />
        <NumberField label="пауза між картками, с" value={gap} min={0} max={10} step={0.5} onChange={setGap} />
        <NumberField label="карток (0 — усі)" value={limit} min={0} max={300} step={1} onChange={setLimit} />
        <label className="small">
          {split ? "персонаж питань" : "персонаж"}
          <CharacterPicker api={api} value={front} language={sides.front} onChange={setFront} />
        </label>
        {split && (
          <label className="small">
            персонаж відповідей
            <CharacterPicker api={api} value={back} language={sides.back} onChange={setBack} />
          </label>
        )}
      </div>
      <label className="check small">
        <input type="checkbox" checked={split} onChange={(e) => setSplit(e.target.checked)} />
        інший персонаж для відповідей
      </label>
      {bilingual && front !== "" && (
        <p className="notice-inline info small">
          Питання {languageName(sides.front!)}, відповіді {languageName(sides.back!)}. Один персонаж говорить лише однією мовою: увімкніть «інший персонаж для відповідей».
        </p>
      )}
      {warnings.map((w) => (
        <p key={w} className="notice-inline small" role="alert">
          {w}
        </p>
      ))}
      <div className="row">
        <button
          className="primary"
          disabled={busy}
          onClick={async () => {
            setBusy(true);
            await onStart({ title, order, limit, repeat, gap, front: front || undefined, back: answers || undefined, steps });
            setBusy(false);
          }}
        >
          {busy ? "…" : "створити урок"}
        </button>
      </div>
    </div>
  );
}

function CharacterPicker({ api, value, language, onChange }: { api: Api; value: string; language: Language | null; onChange: (v: string) => void }) {
  const [options, setOptions] = useState<{ voices: Voice[]; characters: Character[] } | null>(null);
  useEffect(() => {
    let cancelled = false;
    loadVoices(api)
      .then((o) => !cancelled && setOptions(o))
      .catch(() => !cancelled && setOptions({ voices: [], characters: [] }));
    return () => {
      cancelled = true;
    };
  }, [api]);
  const groups = new Map<string, Character[]>();
  for (const c of options?.characters ?? []) {
    const lang = characterLanguage(c, options?.voices ?? []) ?? "";
    groups.set(lang, [...(groups.get(lang) ?? []), c]);
  }
  const ordered = [...groups.entries()].sort(([a], [b]) => (a === language ? -1 : b === language ? 1 : a.localeCompare(b)));
  return (
    <select className="field compact" value={value} onChange={(e) => onChange(e.target.value)}>
      <option value="">стандартний, за мовою тексту</option>
      {ordered.map(([lang, list]) => (
        <optgroup key={lang} label={lang ? languageName(lang) : "інші"}>
          {list.map((c) => (
            <option key={c.id} value={`character:${c.id}`}>
              {c.name}
            </option>
          ))}
        </optgroup>
      ))}
    </select>
  );
}

function NumberField({ label, value, min, max, step, onChange }: { label: string; value: number; min: number; max: number; step: number; onChange: (v: number) => void }) {
  return (
    <label className="small">
      {label}
      <input
        className="field compact"
        type="number"
        value={value}
        min={min}
        max={max}
        step={step}
        onChange={(e) => {
          const v = Number(e.target.value);
          if (!Number.isNaN(v)) onChange(Math.min(max, Math.max(min, v)));
        }}
      />
    </label>
  );
}

type JobListProps = {
  jobs: AudioJob[];
  onRemove: (id: string) => Promise<void>;
  onRebuild: (id: string, exclude: string[]) => Promise<void>;
};

function JobList({ jobs, onRemove, onRebuild }: JobListProps) {
  const [trimming, setTrimming] = useState<string | null>(null);
  if (jobs.length === 0) return null;
  return (
    <div className="panel">
      <strong>Задачі</strong>
      <ul className="jobs">
        {jobs.map((job) => {
          const active = job.status === "queued" || job.status === "running";
          const trimmable = job.status === "done" && job.cards.length > 1;
          return (
            <li key={job.id} className={`job job-${job.status}`}>
              <div className="job-head">
                <span>{job.kind === "lesson" ? `урок «${job.title}»` : "озвучка набору"}</span>
                <span className="muted small">
                  {STATUS[job.status]}
                  {job.status === "running" && ` · ${job.progress}%`}
                  {job.durationMs > 0 && ` · ${formatDuration(job.durationMs)}`}
                </span>
                <span className="job-actions">
                  {trimmable && trimming !== job.id && (
                    <button className="link" onClick={() => setTrimming(job.id)}>
                      прибрати картки
                    </button>
                  )}
                  <button className="link" onClick={() => void onRemove(job.id)}>
                    {active ? "скасувати" : "прибрати"}
                  </button>
                </span>
              </div>
              {active && (
                <div className="usage-track job-progress">
                  <div className="usage-fill" style={{ width: `${Math.max(job.progress, 3)}%` }} />
                </div>
              )}
              {job.error && <p className="form-error small">{job.error}</p>}
              {job.url && <audio className="file-audio" controls preload="none" src={job.url} />}
              {job.status === "done" && job.kind === "lesson" && !job.url && <p className="muted small">файл уроку видалено з бібліотеки</p>}
              {trimming === job.id && (
                <TrimCards
                  job={job}
                  onCancel={() => setTrimming(null)}
                  onRebuild={async (exclude) => {
                    await onRebuild(job.id, exclude);
                    setTrimming(null);
                  }}
                />
              )}
            </li>
          );
        })}
      </ul>
    </div>
  );
}

function TrimCards({ job, onCancel, onRebuild }: { job: AudioJob; onCancel: () => void; onRebuild: (exclude: string[]) => Promise<void> }) {
  const [drop, setDrop] = useState<Set<string>>(new Set());
  const [busy, setBusy] = useState(false);
  const left = job.cards.length - drop.size;
  const toggle = (id: string, on: boolean) =>
    setDrop((prev) => {
      const next = new Set(prev);
      if (on) next.add(id);
      else next.delete(id);
      return next;
    });
  const submit = async () => {
    setBusy(true);
    try {
      await onRebuild([...drop]);
    } finally {
      setBusy(false);
    }
  };
  return (
    <div className="trim-cards">
      <p className="muted small">
        Позначте картки, які вже не треба слухати. Новий урок збереться з уже озвучених фрагментів, без повторної генерації; цей урок
        залишиться в бібліотеці.
      </p>
      <ul className="trim-list">
        {job.cards.map((card) => (
          <li key={card.id}>
            <label className="check">
              <input type="checkbox" checked={drop.has(card.id)} onChange={(e) => toggle(card.id, e.target.checked)} />
              <span>{card.front || "картка без тексту"}</span>
            </label>
          </li>
        ))}
      </ul>
      <div className="row">
        <button className="ghost" onClick={onCancel} disabled={busy}>
          скасувати
        </button>
        <button className="primary" onClick={() => void submit()} disabled={busy || drop.size === 0 || left === 0}>
          {left === 0 ? "залиште хоча б одну картку" : `перезібрати без ${drop.size} ${cardsGenitive(drop.size)}`}
        </button>
      </div>
    </div>
  );
}

function cardsGenitive(n: number): string {
  return n % 10 === 1 && n % 100 !== 11 ? "картки" : "карток";
}

function formatDuration(ms: number): string {
  const s = Math.round(ms / 1000);
  const m = Math.floor(s / 60);
  return m > 0 ? `${m} хв ${s % 60} с` : `${s} с`;
}

export function Characters({ api }: { api: Api }) {
  const [characters, setCharacters] = useState<Character[]>([]);
  const [voices, setVoices] = useState<Voice[]>([]);
  const [editing, setEditing] = useState<Character | "new" | null>(null);
  const [error, setError] = useState<string | null>(null);

  const reload = useCallback(async () => {
    try {
      const options = await loadVoices(api, true);
      setCharacters(options.characters);
      setVoices(options.voices);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  }, [api]);

  useEffect(() => {
    void reload();
  }, [reload]);

  const voiceName = (id: string) => voices.find((v) => v.id === id)?.name ?? id;

  return (
    <div className="panel">
      <div className="list-head">
        <strong>Персонажі</strong>
        {editing === null && (
          <button className="link" onClick={() => setEditing("new")}>
            + персонаж
          </button>
        )}
      </div>
      <p className="muted small">Персонаж — голос із власною швидкістю, висотою, паузами й виразністю. Його можна вибрати для аудіоуроку набору.</p>
      {error && <p className="form-error">{error}</p>}
      {editing !== null && (
        <CharacterForm
          api={api}
          voices={voices}
          character={editing === "new" ? null : editing}
          onDone={async () => {
            setEditing(null);
            await reload();
          }}
          onCancel={() => setEditing(null)}
        />
      )}
      <ul className="characters">
        {characters.map((c) => (
          <li key={c.id}>
            <span>{c.name}</span>
            <span className="muted small">
              {voiceName(c.voice)} · ×{c.params.speed} · {c.params.pitch > 0 ? "+" : ""}
              {c.params.pitch} півтону
            </span>
            {c.origin && <span className="muted small">копія з реєстру</span>}
            {c.public && <span className="chip-tag">у реєстрі · копій: {c.copies}</span>}
            <button
              className="link"
              onClick={async () => {
                try {
                  await api.audio.publishCharacter(c.id, !c.public);
                  await reload();
                } catch (e) {
                  setError(e instanceof Error ? e.message : String(e));
                }
              }}
            >
              {c.public ? "зняти з реєстру" : "опублікувати"}
            </button>
            <button className="link" onClick={() => setEditing(c)}>
              змінити
            </button>
          </li>
        ))}
      </ul>
      {voices.some((v) => v.attribution) && (
        <p className="muted small">
          {voices
            .filter((v) => v.attribution)
            .map((v) => v.attribution)
            .join(" · ")}
        </p>
      )}
    </div>
  );
}

function CharacterForm({ api, voices, character, onDone, onCancel }: { api: Api; voices: Voice[]; character: Character | null; onDone: () => Promise<void>; onCancel: () => void }) {
  const [name, setName] = useState(character?.name ?? "");
  const [voice, setVoice] = useState(character?.voice ?? voices[0]?.id ?? "");
  const [params, setParams] = useState<VoiceParams>(character?.params ?? DEFAULT_PARAMS);
  const [sample, setSample] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [playing, setPlaying] = useState<string | null>(null);
  const language = voices.find((v) => v.id === voice)?.language ?? "uk";
  const text = sample || (language === "uk" ? "Привіт! Я озвучуватиму твої картки." : "Hello! I will read your cards.");

  useEffect(() => () => {
    if (playing) URL.revokeObjectURL(playing);
  }, [playing]);

  const set = (key: keyof VoiceParams, value: number) => setParams((p) => ({ ...p, [key]: value }));

  const preview = async () => {
    setBusy(true);
    setError(null);
    try {
      const blob = await api.audio.preview({ text, voice: `voice:${voice}`, params });
      const url = URL.createObjectURL(blob);
      setPlaying(url);
      await new Audio(url).play();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };

  const save = async () => {
    setBusy(true);
    setError(null);
    try {
      if (character) await api.audio.updateCharacter(character.id, { name, voice, params });
      else await api.audio.createCharacter({ name, voice, params });
      await onDone();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      setBusy(false);
    }
  };

  const remove = async () => {
    if (!character) return;
    setBusy(true);
    try {
      await api.audio.removeCharacter(character.id);
      await onDone();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      setBusy(false);
    }
  };

  return (
    <div className="character-form">
      <div className="audio-grid">
        <label className="small">
          ім'я
          <input className="field compact" value={name} maxLength={60} onChange={(e) => setName(e.target.value)} autoFocus />
        </label>
        <label className="small">
          голос
          <select className="field compact" value={voice} onChange={(e) => setVoice(e.target.value)}>
            {voices.map((v) => (
              <option key={v.id} value={v.id}>
                {v.name} · {v.language === "uk" ? "українська" : "англійська"} · {v.gender === "female" ? "жіночий" : "чоловічий"}
              </option>
            ))}
          </select>
        </label>
        <Slider label="швидкість" value={params.speed} min={0.5} max={2} step={0.05} format={(v) => `×${v.toFixed(2)}`} onChange={(v) => set("speed", v)} />
        <Slider label="висота" value={params.pitch} min={-6} max={6} step={0.5} format={(v) => `${v > 0 ? "+" : ""}${v} пт`} onChange={(v) => set("pitch", v)} />
        <Slider label="пауза між реченнями" value={params.pause} min={0} max={3} step={0.05} format={(v) => `${v.toFixed(2)} с`} onChange={(v) => set("pause", v)} />
        <Slider label="виразність" value={params.expressiveness} min={0} max={1} step={0.5} format={(v) => (v < 0.25 ? "спокійна" : v > 0.75 ? "жвава" : "звичайна")} onChange={(v) => set("expressiveness", v)} />
      </div>
      <input className="field compact" placeholder="текст для прослуховування" value={sample} maxLength={300} onChange={(e) => setSample(e.target.value)} />
      {error && <p className="form-error">{error}</p>}
      <div className="row">
        {character && (
          <button className="link danger" disabled={busy} onClick={() => void remove()}>
            видалити
          </button>
        )}
        <button className="link" disabled={busy || !voice} onClick={() => void preview()}>
          ▶ прослухати
        </button>
        <button className="ghost" onClick={onCancel}>
          скасувати
        </button>
        <button className="primary" disabled={busy || !name.trim() || !voice} onClick={() => void save()}>
          {busy ? "…" : "зберегти"}
        </button>
      </div>
    </div>
  );
}

function Slider({ label, value, min, max, step, format, onChange }: { label: string; value: number; min: number; max: number; step: number; format: (v: number) => string; onChange: (v: number) => void }) {
  return (
    <label className="small slider">
      <span>
        {label} <span className="muted">{format(value)}</span>
      </span>
      <input type="range" min={min} max={max} step={step} value={value} onChange={(e) => onChange(Number(e.target.value))} />
    </label>
  );
}

