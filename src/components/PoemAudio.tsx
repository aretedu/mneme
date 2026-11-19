import { useEffect, useMemo, useRef, useState } from "react";
import type { Api, Poem, Recording } from "../lib/api";
import { stanzasOf, stripStress } from "../lib/poetry";
import { ConfirmDialog } from "./DeckBrowser";
import { Icon } from "./Modal";
import { PlayButton, useVoiceOptions, type Player } from "./PoemSpeech";

type Props = {
  api: Api;
  poem: Poem;
  recordings: Recording[];
  player: Player;
  onSave: (patch: { voice?: string }) => Promise<void>;
  onChanged: () => Promise<void>;
  onError: (e: unknown) => void;
};

const MAX_MS = 10 * 60 * 1000;

export function recorderType(): string | null {
  if (typeof MediaRecorder === "undefined") return null;
  for (const type of ["audio/webm;codecs=opus", "audio/ogg;codecs=opus", "audio/webm", "audio/ogg"]) {
    if (MediaRecorder.isTypeSupported(type)) return type;
  }
  return null;
}

export function PoemAudio({ api, poem, recordings, player, onSave, onChanged, onError }: Props) {
  const options = useVoiceOptions(api, poem.language);
  const stanzas = useMemo(() => stanzasOf(poem.text, poem.stanzaKeys), [poem.text, poem.stanzaKeys]);
  const [target, setTarget] = useState<string>("");
  const [removing, setRemoving] = useState<Recording | null>(null);
  const [savingVoice, setSavingVoice] = useState(false);

  const label = (r: Recording) => {
    if (!r.stanzaKey) return "увесь вірш";
    const i = poem.stanzaKeys.indexOf(r.stanzaKey);
    return i >= 0 ? `строфа ${i + 1}` : "строфа, якої вже немає в тексті";
  };

  return (
    <div className="stack poem-audio">
      <div className="panel">
        <p className="panel-title">Озвучення</p>
        <p className="small muted">Голос або персонаж, яким платформа читає цей вірш. Персонажів можна налаштувати в бібліотеці.</p>
        <div className="audio-voice">
          <select
            className="field"
            value={poem.voice}
            disabled={savingVoice}
            onChange={async (e) => {
              setSavingVoice(true);
              try {
                await onSave({ voice: e.target.value });
              } catch (err) {
                onError(err);
              } finally {
                setSavingVoice(false);
              }
            }}
          >
            {options.length === 0 && <option value={poem.voice}>завантаження…</option>}
            {options.map((o) => (
              <option key={o.value} value={o.value}>
                {o.label}
              </option>
            ))}
          </select>
          <PlayButton player={player} id="audio-all" texts={stanzas.map((s) => s.lines.map((l) => l.text).join("\n"))} parts={stanzas.map((s) => `s${s.index}`)} label="прослухати" />
        </div>
      </div>

      <div className="panel">
        <p className="panel-title">Мої записи</p>
        <p className="small muted">Начитайте вірш своїм голосом. Записи зберігаються у вашій бібліотеці й займають місце.</p>
        <div className="audio-voice">
          <select className="field" value={target} onChange={(e) => setTarget(e.target.value)} aria-label="що записати">
            <option value="">увесь вірш</option>
            {stanzas.map((s) => (
              <option key={s.index} value={s.key}>
                строфа {s.index + 1}: {stripStress(s.lines[0]?.text ?? "").slice(0, 40)}
              </option>
            ))}
          </select>
          <Recorder
            onRecorded={async (blob, ms) => {
              await api.poetry.upload(poem.id, blob, ms, target || null);
              await onChanged();
            }}
            onError={onError}
          />
        </div>
        {target && (
          <blockquote className="sketch-quote">
            {stanzas
              .find((s) => s.key === target)
              ?.lines.map((l) => (
                <p key={l.index}>{l.text}</p>
              ))}
          </blockquote>
        )}
        {recordings.length === 0 ? (
          <p className="small muted">Записів ще немає.</p>
        ) : (
          <ul className="files recordings">
            {recordings.map((r) => (
              <li key={r.id} className="file-row">
                <div className="file-body">
                  <span className="file-name">{label(r)}</span>
                  <span className="muted small">
                    {" "}
                    · {formatDuration(r.durationMs)} · {new Date(r.createdAt).toLocaleString("uk-UA", { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" })}
                  </span>
                </div>
                <div className="file-actions">
                  <PlayButton player={player} id={`rec-${r.id}`} url={r.url} label="слухати" compact />
                  <button className="link danger-text small" onClick={() => setRemoving(r)}>
                    видалити
                  </button>
                </div>
              </li>
            ))}
          </ul>
        )}
      </div>

      {removing && (
        <ConfirmDialog
          title="Видалити запис?"
          text="Файл запису буде видалено з бібліотеки."
          confirm="видалити"
          onClose={() => setRemoving(null)}
          onConfirm={async () => {
            await api.poetry.removeRecording(removing.id);
            await onChanged();
          }}
        />
      )}
    </div>
  );
}

function Recorder({ onRecorded, onError }: { onRecorded: (blob: Blob, ms: number) => Promise<void>; onError: (e: unknown) => void }) {
  const [state, setState] = useState<"idle" | "recording" | "saving">("idle");
  const [elapsed, setElapsed] = useState(0);
  const recorder = useRef<MediaRecorder | null>(null);
  const started = useRef(0);
  const type = recorderType();

  useEffect(() => {
    if (state !== "recording") return;
    const timer = window.setInterval(() => {
      const ms = Date.now() - started.current;
      setElapsed(ms);
      if (ms >= MAX_MS) recorder.current?.stop();
    }, 250);
    return () => window.clearInterval(timer);
  }, [state]);

  useEffect(() => () => recorder.current?.stream.getTracks().forEach((t) => t.stop()), []);

  if (!type) return <span className="small muted">браузер не вміє записувати звук у webm чи ogg</span>;

  const start = async () => {
    try {
      const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
      const rec = new MediaRecorder(stream, { mimeType: type });
      const chunks: Blob[] = [];
      rec.ondataavailable = (e) => e.data.size > 0 && chunks.push(e.data);
      rec.onstop = async () => {
        stream.getTracks().forEach((t) => t.stop());
        const ms = Date.now() - started.current;
        setState("saving");
        try {
          await onRecorded(new Blob(chunks, { type: type.split(";")[0] }), ms);
        } catch (e) {
          onError(e);
        } finally {
          setState("idle");
          setElapsed(0);
        }
      };
      recorder.current = rec;
      started.current = Date.now();
      rec.start(1000);
      setState("recording");
    } catch (e) {
      onError(e instanceof DOMException && e.name === "NotAllowedError" ? new Error("доступ до мікрофона заборонено в браузері") : e);
    }
  };

  if (state === "recording") {
    return (
      <button className="primary danger recording" onClick={() => recorder.current?.stop()}>
        <span className="rec-dot" /> зупинити {formatDuration(elapsed)}
      </button>
    );
  }
  return (
    <button className="primary" disabled={state === "saving"} onClick={() => void start()}>
      <Icon name="mic" size={16} /> {state === "saving" ? "зберігаю…" : "записати"}
    </button>
  );
}

function formatDuration(ms: number): string {
  const s = Math.round(ms / 1000);
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`;
}
