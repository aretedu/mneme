import { useCallback, useEffect, useRef, useState, type CSSProperties } from "react";
import type { Api, Grade } from "../lib/api";
import {
  GRADES,
  advance,
  formatInterval,
  gradeForKey,
  pileDepth,
  sessionProgress,
  shuffleSession,
  startSession,
  type Session,
} from "../lib/review";
import { spokenText, voiceBlock } from "../lib/content";
import { DocView, SpeakButton } from "./DocView";

const BATCH = 20;
const EXIT_MS = 280;
const SHUFFLE_MS = 900;

const EXIT_SIDE: Record<Grade, "left" | "right"> = { again: "left", hard: "left", good: "right", easy: "right" };

const reducedMotion = () => window.matchMedia("(prefers-reduced-motion: reduce)").matches;
const wait = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

type Props = {
  api: Api;
  deckId: string;
  onError: (error: unknown) => void;
  onEmpty: () => void;
};

export function ReviewView({ api, deckId, onError, onEmpty }: Props) {
  const [session, setSession] = useState<Session | null>(null);
  const [revealed, setRevealed] = useState(false);
  const [busy, setBusy] = useState(false);
  const [last, setLast] = useState<string | null>(null);
  const [exit, setExit] = useState<"left" | "right" | null>(null);
  const [shuffling, setShuffling] = useState(false);
  const shuffleTimer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const frontRef = useRef<HTMLButtonElement>(null);
  const backRef = useRef<HTMLButtonElement>(null);

  const flip = (reveal: boolean) => {
    if (busy) return;
    const from = reveal ? frontRef.current : backRef.current;
    const hadFocus = from !== null && document.activeElement === from;
    setRevealed(reveal);
    if (hadFocus) requestAnimationFrame(() => (reveal ? backRef : frontRef).current?.focus({ preventScroll: true }));
  };

  const playShuffle = useCallback(() => {
    if (reducedMotion()) return;
    clearTimeout(shuffleTimer.current);
    setShuffling(true);
    shuffleTimer.current = setTimeout(() => setShuffling(false), SHUFFLE_MS);
  }, []);

  useEffect(() => () => clearTimeout(shuffleTimer.current), []);

  const load = useCallback(
    async (reviewed: number) => {
      try {
        const queue = await api.review.queue(deckId, BATCH);
        setSession(startSession(queue, reviewed));
        if (queue.cards.length > 1) playShuffle();
      } catch (e) {
        onError(e);
        setSession(startSession({ due: 0, new: 0, newTotal: 0, cards: [] }, reviewed));
      }
    },
    [api, deckId, onError, playShuffle],
  );

  useEffect(() => {
    setSession(null);
    setRevealed(false);
    setLast(null);
    setExit(null);
    void load(0);
  }, [load]);

  const current = session?.items[0];

  const answer = useCallback(
    async (grade: Grade) => {
      if (!session || !current || busy || shuffling) return;
      setBusy(true);
      setExit(EXIT_SIDE[grade]);
      try {
        const [state] = await Promise.all([api.review.answer(current.id, grade), wait(reducedMotion() ? 0 : EXIT_MS)]);
        setLast(formatInterval(state.intervalDays));
        const next = advance(session);
        setRevealed(false);
        if (next.items.length === 0) {
          await load(next.reviewed);
        } else {
          setSession(next);
        }
      } catch (e) {
        onError(e);
      } finally {
        setExit(null);
        setBusy(false);
      }
    },
    [api, busy, current, load, onError, session, shuffling],
  );

  const shuffle = () => {
    if (!session || busy) return;
    setRevealed(false);
    setSession(shuffleSession(session));
    playShuffle();
  };

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement) return;
      if (e.ctrlKey || e.metaKey || e.altKey || !current || shuffling) return;
      const ownButton = e.target instanceof HTMLButtonElement && e.target.closest(".review") !== null;
      if (ownButton && (e.key === " " || e.key === "Enter")) return;
      if (!revealed) {
        if (e.key === " " || e.key === "Enter") {
          e.preventDefault();
          setRevealed(true);
        }
        return;
      }
      const grade = gradeForKey(e.key);
      if (grade) {
        e.preventDefault();
        void answer(grade);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [revealed, answer, current, shuffling]);

  if (!session) return <p className="empty">завантаження…</p>;

  if (!current) {
    const waiting =
      session.waiting > 0 ? (
        <p className="muted small">
          ліміт нових на сьогодні вичерпано, ще {session.waiting} чекають на завтра
        </p>
      ) : null;
    if (session.reviewed === 0) {
      return (
        <div className="empty">
          <p>На зараз нічого повторювати.</p>
          {waiting}
          <button className="ghost" onClick={onEmpty}>
            до карток
          </button>
        </div>
      );
    }
    return (
      <div className="done">
        <p className="done-title">Готово</p>
        <p className="muted">повторено: {session.reviewed}</p>
        {waiting}
        <button className="primary" onClick={() => void load(session.reviewed)}>
          перевірити ще
        </button>
      </div>
    );
  }

  const depth = pileDepth(session.items.length);
  const progress = sessionProgress(session);
  const cardClass = ["flashcard", revealed && "flipped", exit && `exit-${exit}`].filter(Boolean).join(" ");

  return (
    <section className="review">
      <div className="review-head">
        <dl className="counters">
          <div className="counter">
            <dt>до повторення</dt>
            <dd>{session.due}</dd>
          </div>
          <div className="counter">
            <dt>нових</dt>
            <dd>{session.fresh}</dd>
          </div>
        </dl>
        <div className="review-tools">
          {last && <span className="muted small">попередня: {last}</span>}
          <button className="link" onClick={shuffle} disabled={busy || shuffling || session.items.length < 2}>
            перемішати
          </button>
        </div>
      </div>

      <div
        className="progress"
        role="progressbar"
        aria-label="прогрес сесії"
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={Math.round(progress * 100)}
      >
        <span style={{ width: `${progress * 100}%` }} />
      </div>

      <div className="table">
        {Array.from({ length: depth }, (_, i) => (
          <span key={i} className="pile-card" style={{ "--d": i + 1 } as CSSProperties} aria-hidden />
        ))}

        {shuffling ? (
          <div className="riffle" aria-label="колода перемішується">
            {Array.from({ length: 6 }, (_, i) => (
              <span
                key={i}
                className="riffle-card"
                style={{ "--i": i, "--side": i % 2 === 0 ? -1 : 1 } as CSSProperties}
                aria-hidden
              />
            ))}
          </div>
        ) : (
          <div key={current.id} className={cardClass}>
            <button
              ref={frontRef}
              className="face front"
              onClick={() => flip(true)}
              aria-hidden={revealed}
              tabIndex={revealed ? -1 : 0}
              aria-label={`${current.title}. Показати відповідь`}
            >
              {current.state.new && <span className="badge">нова</span>}
              {current.image && (
                <img
                  className="flash-image"
                  src={current.image.url}
                  alt=""
                  width={current.image.width}
                  height={current.image.height}
                />
              )}
              <DocView doc={current.front} reveal={false} className="flash-title" />
              <span className="hint">натисніть або пробіл</span>
            </button>
            <button
              ref={backRef}
              className="face reverse"
              onClick={() => flip(false)}
              aria-hidden={!revealed}
              tabIndex={revealed ? 0 : -1}
              aria-label="сховати відповідь"
            >
              <DocView doc={current.front} className="flash-title flash-title-small" />
              <DocView doc={current.back} className="flash-content" />
            </button>
          </div>
        )}
      </div>

      {!shuffling && <ReviewSpeech api={api} item={current} revealed={revealed} />}

      <div className={revealed && !exit ? "answers" : "answers hidden"}>
        {GRADES.map(({ grade, label, key }) => (
          <button
            key={grade}
            className={grade === "good" ? "primary" : grade === "again" ? "ghost again" : "ghost"}
            onClick={() => void answer(grade)}
            disabled={!revealed || busy}
          >
            {label} <kbd>{key}</kbd>
          </button>
        ))}
      </div>
    </section>
  );
}

function ReviewSpeech({ api, item, revealed }: { api: Api; item: { id: string; front: import("../lib/api").Doc; back: import("../lib/api").Doc }; revealed: boolean }) {
  const side = revealed ? "back" : "front";
  const doc = revealed ? item.back : item.front;
  const voice = voiceBlock(doc);
  const text = voice?.text || spokenText(doc);
  if (!text.trim()) return null;
  return (
    <div className="review-speech">
      <SpeakButton
        key={`${item.id}:${side}`}
        api={api}
        text={text}
        voice={voice?.voice}
        subject={`cards/${item.id}/${side}`}
        autoplay={voice?.autoplay}
        label={revealed ? "озвучити відповідь" : "озвучити питання"}
      />
    </div>
  );
}
