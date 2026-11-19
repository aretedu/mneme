import { useCallback, useEffect, useRef, useState } from "react";
import type { Api, Character, Voice } from "../lib/api";
import { toSpeech } from "../lib/poetry";
import { Icon } from "./Modal";

export type VoiceOption = { value: string; label: string };

export function useVoiceOptions(api: Api, language: string): VoiceOption[] {
  const [options, setOptions] = useState<VoiceOption[]>([]);
  useEffect(() => {
    let cancelled = false;
    Promise.all([api.audio.voices().catch(() => ({ voices: [] as Voice[], defaults: {} })), api.audio.characters().catch(() => [] as Character[])]).then(([v, characters]) => {
      if (cancelled) return;
      const voices = v.voices.filter((x) => x.language === language);
      setOptions([
        { value: "", label: "голос за замовчуванням" },
        ...characters.map((c) => ({ value: `character:${c.id}`, label: `персонаж: ${c.name}` })),
        ...voices.map((x) => ({ value: `voice:${x.id}`, label: `голос: ${x.name}` })),
      ]);
    });
    return () => {
      cancelled = true;
    };
  }, [api, language]);
  return options;
}

export function usePlayer(api: Api, voice: string, subject: string) {
  const [playing, setPlaying] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const audio = useRef<HTMLAudioElement | null>(null);
  const run = useRef(0);

  const stop = useCallback(() => {
    run.current++;
    audio.current?.pause();
    audio.current = null;
    setPlaying(null);
    setLoading(false);
  }, []);

  useEffect(() => stop, [stop]);

  const playUrl = (url: string, token: number) =>
    new Promise<void>((resolve, reject) => {
      if (token !== run.current) return resolve();
      const el = new Audio(url);
      audio.current = el;
      el.onended = () => resolve();
      el.onerror = () => reject(new Error("не вдалося відтворити аудіо"));
      el.play().catch(reject);
    });

  const speak = useCallback(
    async (id: string, texts: string[], parts?: string[]) => {
      stop();
      const token = ++run.current;
      setPlaying(id);
      setError(null);
      try {
        for (const [i, text] of texts.entries()) {
          if (token !== run.current) return;
          if (!text.trim()) continue;
          setLoading(true);
          const part = parts?.[i];
          const { clip } = await api.audio.speak({ text: toSpeech(text), voice: voice || undefined, subject: part ? `${subject}/${part}` : subject });
          setLoading(false);
          await playUrl(clip.url, token);
        }
      } catch (e) {
        if (token === run.current) setError(e instanceof Error ? e.message : String(e));
      } finally {
        if (token === run.current) {
          setPlaying(null);
          setLoading(false);
        }
      }
    },
    [api, voice, subject, stop],
  );

  const play = useCallback(
    async (id: string, url: string) => {
      stop();
      const token = ++run.current;
      setPlaying(id);
      setError(null);
      try {
        await playUrl(url, token);
      } catch (e) {
        if (token === run.current) setError(e instanceof Error ? e.message : String(e));
      } finally {
        if (token === run.current) setPlaying(null);
      }
    },
    [stop],
  );

  return { playing, loading, error, speak, play, stop };
}

export type Player = ReturnType<typeof usePlayer>;

export function PlayButton({ player, id, texts, parts, url, label, compact }: { player: Player; id: string; texts?: string[]; parts?: string[]; url?: string; label: string; compact?: boolean }) {
  const active = player.playing === id;
  const busy = active && player.loading;
  const toggle = () => {
    if (active) player.stop();
    else if (url) void player.play(id, url);
    else void player.speak(id, texts ?? [], parts);
  };
  if (compact) {
    return (
      <button type="button" className={active ? "speak-icon active" : "speak-icon"} onClick={toggle} title={label} aria-label={label}>
        {busy ? <span className="spinner" /> : <Icon name={active ? "stop" : "speaker"} size={16} />}
      </button>
    );
  }
  return (
    <button type="button" className={active ? "ghost speak-button active" : "ghost speak-button"} onClick={toggle}>
      {busy ? <span className="spinner" /> : <Icon name={active ? "stop" : "speaker"} size={16} />} {active ? "стоп" : label}
    </button>
  );
}
