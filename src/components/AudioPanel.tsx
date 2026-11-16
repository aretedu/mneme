import { useCallback, useEffect, useRef, useState } from "react";
import type { Api, AudioJob, Character, Deck, LessonScript, LessonStep, Voice, VoiceParams } from "../lib/api";
import { loadVoices, VoicePicker } from "./PluginForm";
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
      <BundleForm api={api} onStart={(front, back) => run(() => api.audio.bundle(deck.id, { front, back }))} />
      <LessonForm api={api} deck={deck} onStart={(script) => run(() => api.audio.lesson(deck.id, script))} />
      <JobList jobs={jobs} onRemove={(id) => run(async () => {
        await api.audio.removeJob(id);
        return jobs.find((j) => j.id === id)!;
      })} />
      <p className="muted small">
        Персонажів можна створити й налаштувати в <a {...linkProps({ page: "library", section: "characters" })}>бібліотеці</a> або взяти з{" "}
        <a {...linkProps({ page: "registry", section: "characters", q: "" })}>реєстру</a>.
      </p>
    </section>
  );
}

function BundleForm({ api, onStart }: { api: Api; onStart: (front: string, back: string) => Promise<void> }) {
  const [front, setFront] = useState("");
  const [back, setBack] = useState("");
  const [busy, setBusy] = useState(false);
  return (
    <div className="panel">
      <strong>Озвучити всю колоду</strong>
      <p className="muted small">Кожна сторона кожної картки отримає готову озвучку, кнопка ▶ на картках грає одразу. Файли з'являться в бібліотеці.</p>
      <div className="audio-grid">
        <label className="small">
          голос питань
          <VoicePicker api={api} value={front} onChange={setFront} />
        </label>
        <label className="small">
          голос відповідей
          <VoicePicker api={api} value={back} onChange={setBack} />
        </label>
      </div>
      <div className="row">
        <button
          className="primary"
          disabled={busy}
          onClick={async () => {
            setBusy(true);
            await onStart(front, back);
            setBusy(false);
          }}
        >
          {busy ? "…" : "озвучити"}
        </button>
      </div>
    </div>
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
  const [busy, setBusy] = useState(false);

  const steps = PRESETS.find((p) => p.id === preset)!.steps(pause);

  return (
    <div className="panel">
      <strong>Аудіоурок</strong>
      <p className="muted small">Один файл для прослуховування без екрана: картки за сценарієм, з паузами, повторами й різними голосами.</p>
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
            <option value="deck">як у колоді</option>
            <option value="shuffle">перемішати</option>
            <option value="reverse">з кінця</option>
          </select>
        </label>
        <NumberField label="пауза для відповіді, с" value={pause} min={0.5} max={10} step={0.5} onChange={setPause} />
        <NumberField label="повторити урок, разів" value={repeat} min={1} max={5} step={1} onChange={setRepeat} />
        <NumberField label="пауза між картками, с" value={gap} min={0} max={10} step={0.5} onChange={setGap} />
        <NumberField label="карток (0 — усі)" value={limit} min={0} max={300} step={1} onChange={setLimit} />
        <label className="small">
          голос питань
          <VoicePicker api={api} value={front} onChange={setFront} />
        </label>
        <label className="small">
          голос відповідей
          <VoicePicker api={api} value={back} onChange={setBack} />
        </label>
      </div>
      <div className="row">
        <button
          className="primary"
          disabled={busy}
          onClick={async () => {
            setBusy(true);
            await onStart({ title, order, limit, repeat, gap, front: front || undefined, back: back || undefined, steps });
            setBusy(false);
          }}
        >
          {busy ? "…" : "створити урок"}
        </button>
      </div>
    </div>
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

function JobList({ jobs, onRemove }: { jobs: AudioJob[]; onRemove: (id: string) => Promise<void> }) {
  if (jobs.length === 0) return null;
  return (
    <div className="panel">
      <strong>Задачі</strong>
      <ul className="jobs">
        {jobs.map((job) => {
          const active = job.status === "queued" || job.status === "running";
          return (
            <li key={job.id} className={`job job-${job.status}`}>
              <div className="job-head">
                <span>{job.kind === "lesson" ? `урок «${job.title}»` : "озвучка колоди"}</span>
                <span className="muted small">
                  {STATUS[job.status]}
                  {job.status === "running" && ` · ${job.progress}%`}
                  {job.kind === "bundle" && job.clips > 0 && ` · кліпів: ${job.clips}`}
                  {job.durationMs > 0 && ` · ${formatDuration(job.durationMs)}`}
                </span>
                <button className="link" onClick={() => void onRemove(job.id)}>
                  {active ? "скасувати" : "прибрати"}
                </button>
              </div>
              {active && (
                <div className="usage-track job-progress">
                  <div className="usage-fill" style={{ width: `${Math.max(job.progress, 3)}%` }} />
                </div>
              )}
              {job.error && <p className="form-error small">{job.error}</p>}
              {job.url && <audio className="file-audio" controls preload="none" src={job.url} />}
              {job.status === "done" && job.kind === "lesson" && !job.url && <p className="muted small">файл уроку видалено з бібліотеки</p>}
            </li>
          );
        })}
      </ul>
    </div>
  );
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
      <p className="muted small">Персонаж — голос із власною швидкістю, висотою, паузами й виразністю. Його можна вибрати для озвучки картки або уроку.</p>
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

