import { useCallback, useEffect, useRef, useState, type CSSProperties, type PointerEvent } from "react";
import type { Api, Grade, QueueMode } from "../lib/api";
import {
  GRADES,
  advance,
  formatInterval,
  formatSeen,
  gradeForKey,
  pileDepth,
  sessionProgress,
  shuffleSession,
  startSession,
  swipeGrade,
  type Session,
} from "../lib/review";
import { DocView } from "./DocView";

const BATCH = 20;
const EXIT_MS = 280;
const SHUFFLE_MS = 900;

const EXIT_SIDE: Record<Grade, "left" | "right"> = { again: "left", hard: "left", good: "right", easy: "right" };
const DRAG_START = 8;

type Drag = { id: number; x: number; y: number; width: number; active: boolean };

const reducedMotion = () => window.matchMedia("(prefers-reduced-motion: reduce)").matches;
const wait = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

type Props = {
  api: Api;
  deckId: string;
  onError: (error: unknown) => void;
  onEmpty: () => void;
};

export function ReviewView({ api, deckId, onError, onEmpty }: Props) {
  const [mode, setMode] = useState<QueueMode>("due");
  const [session, setSession] = useState<Session | null>(null);
  const [revealed, setRevealed] = useState(false);
  const [busy, setBusy] = useState(false);
  const [last, setLast] = useState<string | null>(null);
  const [exit, setExit] = useState<"left" | "right" | null>(null);
  const [shuffling, setShuffling] = useState(false);
  const shuffleTimer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const frontRef = useRef<HTMLButtonElement>(null);
  const backRef = useRef<HTMLButtonElement>(null);
  const drag = useRef<Drag | null>(null);
  const dragged = useRef(false);
  const [dx, setDx] = useState(0);

  const flip = (reveal: boolean) => {
    if (busy) return;
    if (dragged.current) {
      dragged.current = false;
      return;
    }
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
        const queue = await api.review.queue(deckId, BATCH, mode);
        setSession(startSession(queue, reviewed));
        if (queue.cards.length > 1) playShuffle();
      } catch (e) {
        onError(e);
        setSession(startSession({ due: 0, new: 0, newTotal: 0, retired: 0, cards: [] }, reviewed));
      }
    },
    [api, deckId, mode, onError, playShuffle],
  );

  useEffect(() => {
    setMode("due");
  }, [deckId]);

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
        setDx(0);
        setExit(null);
        setBusy(false);
      }
    },
    [api, busy, current, load, onError, session, shuffling],
  );

  const onPointerDown = (e: PointerEvent<HTMLDivElement>) => {
    if (busy || shuffling || (e.pointerType === "mouse" && e.button !== 0)) return;
    drag.current = { id: e.pointerId, x: e.clientX, y: e.clientY, width: e.currentTarget.offsetWidth, active: false };
    dragged.current = false;
  };

  const onPointerMove = (e: PointerEvent<HTMLDivElement>) => {
    const d = drag.current;
    if (!d || d.id !== e.pointerId) return;
    const moveX = e.clientX - d.x;
    const moveY = e.clientY - d.y;
    if (!d.active) {
      if (Math.abs(moveX) < DRAG_START || Math.abs(moveX) < Math.abs(moveY)) return;
      d.active = true;
      e.currentTarget.setPointerCapture(e.pointerId);
    }
    setDx(moveX);
  };

  const onPointerEnd = (e: PointerEvent<HTMLDivElement>) => {
    const d = drag.current;
    if (!d || d.id !== e.pointerId) return;
    drag.current = null;
    if (!d.active) return;
    dragged.current = true;
    const grade = e.type === "pointerup" ? swipeGrade(e.clientX - d.x, d.width) : null;
    if (grade) void answer(grade);
    else setDx(0);
  };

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
      if (!revealed && (e.key === " " || e.key === "Enter")) {
        e.preventDefault();
        setRevealed(true);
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
          <p>{mode === "stale" ? "Ви ще не повторювали жодної картки цього набору." : "На зараз нічого повторювати."}</p>
          {mode === "due" && waiting}
          <div className="empty-actions">
            {mode === "due" ? (
              <button className="primary" onClick={() => setMode("stale")}>
                повторити давно не бачені
              </button>
            ) : (
              <button className="ghost" onClick={() => setMode("due")}>
                до звичайного повторення
              </button>
            )}
            <button className="ghost" onClick={onEmpty}>
              до карток
            </button>
          </div>
        </div>
      );
    }
    return (
      <div className="done">
        <p className="done-title">Готово</p>
        <p className="muted">повторено: {session.reviewed}</p>
        {mode === "due" && waiting}
        <div className="empty-actions">
          <button className="primary" onClick={() => void load(session.reviewed)}>
            {mode === "stale" ? "ще давно не бачені" : "перевірити ще"}
          </button>
          {mode === "due" ? (
            <button className="ghost" onClick={() => setMode("stale")}>
              давно не бачені
            </button>
          ) : (
            <button className="ghost" onClick={() => setMode("due")}>
              до звичайного повторення
            </button>
          )}
        </div>
      </div>
    );
  }

  const depth = pileDepth(session.items.length);
  const progress = sessionProgress(session);
  const cardClass = ["flashcard", revealed && "flipped", exit && `exit-${exit}`].filter(Boolean).join(" ");
  const pull = Math.min(1, Math.abs(dx) / 120);

  return (
    <section className="review">
      <div className="review-head">
        {mode === "due" ? (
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
        ) : (
          <dl className="counters">
            <div className="counter">
              <dt>давно не бачені</dt>
              <dd>{session.due}</dd>
            </div>
            <div className="counter">
              <dt>вивчені</dt>
              <dd>{session.retired}</dd>
            </div>
          </dl>
        )}
        <div className="review-tools">
          {last && <span className="muted small">попередня: {last}</span>}
          <button className="link" onClick={() => setMode(mode === "due" ? "stale" : "due")} disabled={busy}>
            {mode === "due" ? "давно не бачені" : "звичайне повторення"}
          </button>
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
          <div className="riffle" aria-label="картки перемішуються">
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
          <div
            key={current.id}
            className={dx === 0 ? "swipe" : "swipe dragging"}
            style={{ translate: `${dx}px 0`, rotate: `${dx / 32}deg` }}
            onPointerDown={onPointerDown}
            onPointerMove={onPointerMove}
            onPointerUp={onPointerEnd}
            onPointerCancel={onPointerEnd}
          >
            <span className="swipe-label again" style={{ opacity: dx < 0 ? pull : 0 }} aria-hidden>
              ще раз
            </span>
            <span className="swipe-label good" style={{ opacity: dx > 0 ? pull : 0 }} aria-hidden>
              знаю
            </span>
            <div className={cardClass}>
              <button
                ref={frontRef}
                className="face front"
                onClick={() => flip(true)}
                aria-hidden={revealed}
                tabIndex={revealed ? -1 : 0}
                aria-label={`${current.title}. Показати відповідь`}
              >
                <span className="face-badges">
                  {current.state.new && <span className="badge">нова</span>}
                  {current.state.retired && <span className="badge retired">вивчена</span>}
                  {mode === "stale" && <span className="badge quiet">{formatSeen(current.state.reviewedAt)}</span>}
                </span>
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
                <span className="hint">натисніть, щоб побачити відповідь · свайп ← ще раз, → знаю</span>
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
          </div>
        )}
      </div>

      <div className={exit || shuffling ? "answers hidden" : "answers"}>
        {GRADES.map(({ grade, label }) => (
          <button
            key={grade}
            className={grade === "good" ? "primary" : "ghost again"}
            onClick={() => void answer(grade)}
            disabled={busy || shuffling}
          >
            {grade === "again" && <span aria-hidden>←</span>}
            {label}
            {grade === "good" && <span aria-hidden>→</span>}
          </button>
        ))}
      </div>
    </section>
  );
}
