import { useCallback, useEffect, useMemo, useState } from "react";
import type { Api, Association, Grade, Lesson, Poem, Recording } from "../lib/api";
import { ApiError } from "../lib/api";
import { fadeMask, firstLetter, segments, stanzasOf, STAGE_LABELS, stripStress, words, type Stanza } from "../lib/poetry";
import { DrawingView } from "./Sketch";
import { PlayButton, type Player } from "./PoemSpeech";

type Props = {
  api: Api;
  poem: Poem;
  associations: Association[];
  recordings: Recording[];
  player: Player;
};

const GRADES: { grade: Grade; label: string; key: string }[] = [
  { grade: "again", label: "не згадав", key: "1" },
  { grade: "hard", label: "важко", key: "2" },
  { grade: "good", label: "добре", key: "3" },
  { grade: "easy", label: "легко", key: "4" },
];

const HINTS: Record<string, string> = {
  read: "Прочитайте строфу вголос кілька разів, прослухайте її. Коли відчуєте ритм, переходьте далі.",
  fade1: "Частину слів сховано. Прочитайте строфу повністю, згадуючи пропущене. Натисніть на пропуск, щоб підглянути.",
  fade2: "Сховано більшість слів. Промовте строфу, спираючись на те, що лишилося.",
  letters: "Від кожного слова лишилася перша літера. Промовте строфу повністю.",
  images: "Рядки з малюнками заховано за вашими асоціаціями. Згадайте їх за малюнком і сусідніми рядками.",
  recall: "Промовте строфу з пам'яті. Якщо застрягли, відкрийте наступний рядок підказкою.",
  chain: "Промовте строфу вище і цю разом, без зупинки між ними.",
  review: "Повторення: промовте строфу з пам'яті, потім перевірте себе.",
};

export function LearnView({ api, poem, associations, recordings, player }: Props) {
  const [lesson, setLesson] = useState<Lesson | null>(null);
  const [revealed, setRevealed] = useState(false);
  const [peeked, setPeeked] = useState<Set<string>>(new Set());
  const [shownLines, setShownLines] = useState(0);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const stanzas = useMemo(() => stanzasOf(poem.text, poem.stanzaKeys), [poem.text, poem.stanzaKeys]);

  const load = useCallback(async () => {
    setError(null);
    try {
      setLesson(await api.poetry.lesson(poem.id));
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  }, [api, poem.id]);

  useEffect(() => {
    void load();
  }, [load, poem.version, associations.length]);

  const step = lesson?.next ?? null;
  const stepKey = step ? `${step.stanzaKey}:${step.mode}` : "";

  useEffect(() => {
    setRevealed(step?.mode === "read");
    setPeeked(new Set());
    setShownLines(0);
  }, [stepKey, step?.mode]);

  const answer = useCallback(
    async (grade: Grade) => {
      if (!step || busy) return;
      setBusy(true);
      setError(null);
      player.stop();
      try {
        setLesson(await api.poetry.answer(poem.id, step.stanzaKey, step.mode, grade));
      } catch (e) {
        if (e instanceof ApiError && e.status === 409) await load();
        else setError(e instanceof Error ? e.message : String(e));
      } finally {
        setBusy(false);
      }
    },
    [api, poem.id, step, busy, load, player],
  );

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (!step || e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement || e.metaKey || e.ctrlKey || e.altKey) return;
      if (e.key === " " && !revealed) {
        e.preventDefault();
        setRevealed(true);
        return;
      }
      if (!revealed) return;
      if (step.mode === "read") {
        if (e.key === "Enter" || e.key === "3") void answer("good");
        return;
      }
      const hit = GRADES.find((g) => g.key === e.key);
      if (hit) void answer(hit.grade);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [step, revealed, answer]);

  if (error && !lesson) return <p className="form-error">{error}</p>;
  if (!lesson) return <p className="empty">завантаження…</p>;

  const learned = lesson.stanzas.filter((s) => s.stage === "learned").length;

  return (
    <div className="stack learn">
      <div className="learn-strip" aria-label={`вивчено строф: ${learned} з ${lesson.stanzas.length}`}>
        {lesson.stanzas.map((s) => (
          <span
            key={s.index}
            className={["learn-dot", `stage-${s.stage}`, step?.stanza === s.index ? "current" : "", s.started ? "" : "fresh"].join(" ")}
            title={`строфа ${s.index + 1}: ${STAGE_LABELS[s.stage] ?? s.stage}`}
          />
        ))}
        <span className="muted small learn-count">
          {learned}/{lesson.stanzas.length}
        </span>
      </div>

      {!step ? (
        <Done lesson={lesson} onReset={async () => {
          await api.poetry.resetLearning(poem.id);
          await load();
        }} />
      ) : (
        <div className="learn-card panel">
          <div className="learn-head">
            <div>
              <span className="learn-stage">{STAGE_LABELS[step.mode] ?? step.mode}</span>
              <span className="muted small"> · строфа {step.stanza + 1}</span>
            </div>
            <div className="learn-listen">
              <PlayButton player={player} id={`learn-${stepKey}`} texts={step.stanzas.map((i) => textOf(stanzas[i]))} parts={step.stanzas.map((i) => `s${i}`)} label="прослухати" compact />
              {recordings
                .filter((r) => r.stanzaKey === step.stanzaKey)
                .slice(0, 1)
                .map((r) => (
                  <PlayButton key={r.id} player={player} id={`rec-${r.id}`} url={r.url} label="мій запис" />
                ))}
            </div>
          </div>
          <p className="muted small learn-hint">{HINTS[step.mode]}</p>

          <div className="learn-verse">
            {step.stanzas.map((index, n) => {
              const stanza = stanzas[index];
              if (!stanza) return null;
              return (
                <StanzaView
                  key={index}
                  stanza={stanza}
                  mode={step.mode}
                  revealed={revealed}
                  previous={step.mode === "chain" && n === 0}
                  associations={associations}
                  peeked={peeked}
                  onPeek={(id) => setPeeked((prev) => new Set(prev).add(id))}
                  shownLines={shownLines}
                  firstOfStep={n === 0}
                />
              );
            })}
          </div>

          {error && <p className="form-error">{error}</p>}

          {step.mode === "read" ? (
            <div className="answers">
              <button className="ghost" disabled={busy} onClick={() => void answer("hard")}>
                ще раз
              </button>
              <button className="primary" disabled={busy} onClick={() => void answer("good")}>
                далі
              </button>
            </div>
          ) : !revealed ? (
            <div className="answers">
              {(step.mode === "recall" || step.mode === "review" || step.mode === "chain") && (
                <button className="ghost" onClick={() => setShownLines((n) => n + 1)}>
                  підказка
                </button>
              )}
              <button className="primary" onClick={() => setRevealed(true)}>
                перевірити <span className="kbd">пробіл</span>
              </button>
            </div>
          ) : (
            <div className="answers">
              {GRADES.map((g) => (
                <button key={g.grade} className={g.grade === "good" ? "primary" : g.grade === "again" ? "ghost again" : "ghost"} disabled={busy} onClick={() => void answer(g.grade)}>
                  {g.label} <span className="kbd">{g.key}</span>
                </button>
              ))}
            </div>
          )}
        </div>
      )}
    </div>
  );
}

function textOf(stanza: Stanza | undefined): string {
  return stanza ? stanza.lines.map((l) => l.text).join("\n") : "";
}

type StanzaProps = {
  stanza: Stanza;
  mode: string;
  revealed: boolean;
  previous: boolean;
  associations: Association[];
  peeked: Set<string>;
  onPeek: (id: string) => void;
  shownLines: number;
  firstOfStep: boolean;
};

function StanzaView({ stanza, mode, revealed, previous, associations, peeked, onPeek, shownLines, firstOfStep }: StanzaProps) {
  const total = stanza.lines.reduce((n, l) => n + words(l.text).length, 0);
  const ratio = mode === "fade1" ? 0.35 : mode === "fade2" ? 0.7 : 0;
  const mask = useMemo(() => fadeMask(total, ratio, `${stanza.key}:${mode}`), [total, ratio, stanza.key, mode]);
  const attached = associations.filter((a) => !a.detached && a.lineStart >= stanza.lines[0]!.index && a.lineEnd <= stanza.lines[stanza.lines.length - 1]!.index);

  if (revealed) {
    return (
      <div className={previous ? "learn-stanza previous" : "learn-stanza"}>
        {stanza.lines.map((l) => (
          <p key={l.index} className="verse-line">
            {l.text}
          </p>
        ))}
      </div>
    );
  }

  if (mode === "recall" || mode === "review" || mode === "chain") {
    return (
      <div className={previous ? "learn-stanza previous" : "learn-stanza"}>
        {stanza.lines.map((l, i) => {
          const hinted = i < shownLines;
          const cue = firstOfStep && i === 0;
          return (
            <p key={l.index} className="verse-line hidden-line">
              {hinted ? (
                words(l.text).map((w) => firstLetter(w.text)).join(" ")
              ) : cue ? (
                <>
                  {stripStress(words(l.text)[0]?.text ?? "")} <span className="line-blank" />
                </>
              ) : (
                <span className="line-blank" />
              )}
            </p>
          );
        })}
      </div>
    );
  }

  let order = 0;
  const covered = new Set<number>();
  const blocks: { start: number; end: number; association: Association }[] = [];
  if (mode === "images") {
    for (const a of attached) {
      if (range(a.lineStart, a.lineEnd).some((i) => covered.has(i))) continue;
      range(a.lineStart, a.lineEnd).forEach((i) => covered.add(i));
      blocks.push({ start: a.lineStart, end: a.lineEnd, association: a });
    }
  }

  return (
    <div className={previous ? "learn-stanza previous" : "learn-stanza"}>
      {stanza.lines.map((l) => {
        const block = blocks.find((b) => b.start === l.index);
        if (block) {
          return (
            <div key={l.index} className="learn-picture">
              <DrawingView drawing={block.association.drawing} label={`асоціація до ${block.end > block.start ? "рядків" : "рядка"}`} />
            </div>
          );
        }
        if (covered.has(l.index)) return null;
        return (
          <p key={l.index} className="verse-line">
            {segments(l.text).map((seg, i) => {
              if (!seg.word) return <span key={i}>{seg.text}</span>;
              const n = order++;
              const id = `${l.index}:${seg.word.start}`;
              if (mode === "letters") return <span key={i} className="letters">{firstLetter(seg.text)}</span>;
              if (mask.has(n) && !peeked.has(id)) {
                return (
                  <button key={i} type="button" className="word-blank" style={{ minWidth: `${Math.max(2, stripStress(seg.text).length * 0.62)}em` }} onClick={() => onPeek(id)} aria-label="підглянути слово" />
                );
              }
              return (
                <span key={i} className={mask.has(n) ? "peeked" : undefined}>
                  {stripStress(seg.text)}
                </span>
              );
            })}
          </p>
        );
      })}
    </div>
  );
}

function Done({ lesson, onReset }: { lesson: Lesson; onReset: () => Promise<void> }) {
  const [confirm, setConfirm] = useState(false);
  const next = lesson.nextDueAt ? new Date(lesson.nextDueAt) : null;
  return (
    <div className="done">
      <p className="done-title">Готово</p>
      <p className="muted">{next ? `Наступне повторення ${next.toLocaleDateString("uk-UA", { day: "numeric", month: "long" })}.` : "Усі строфи вивчено."}</p>
      {confirm ? (
        <div className="answers">
          <button className="ghost" onClick={() => setConfirm(false)}>
            ні
          </button>
          <button className="primary danger" onClick={() => void onReset()}>
            так, почати з нуля
          </button>
        </div>
      ) : (
        <button className="link" onClick={() => setConfirm(true)}>
          почати вивчення заново
        </button>
      )}
    </div>
  );
}

function range(a: number, b: number): number[] {
  return Array.from({ length: b - a + 1 }, (_, i) => a + i);
}
