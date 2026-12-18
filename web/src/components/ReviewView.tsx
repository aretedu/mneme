import { useCallback, useEffect, useRef, useState, type CSSProperties, type PointerEvent } from "react";
import { ApiError, type Api, type Grade, type ReviewSession } from "../lib/api";
import { GRADES, gradeForKey, isUndoKey, pileDepth, sessionProgress, swipeGrade } from "../lib/review";
import { ConfirmDialog } from "./DeckBrowser";
import { DocView } from "./DocView";
import { Icon } from "./Modal";

const EXIT_MS = 280;
const SHUFFLE_MS = 900;

const EXIT_SIDE: Record<Grade, "left" | "right"> = { again: "left", hard: "left", good: "right", easy: "right" };
const DRAG_START = 8;

type Drag = { id: number; x: number; y: number; width: number; active: boolean };

const waitingNote = (n: number) => {
  const tens = n % 100;
  const units = n % 10;
  if (units === 1 && tens !== 11) return `на сьогодні досить, ще ${n} картка чекає на завтра`;
  if (units >= 2 && units <= 4 && (tens < 12 || tens > 14)) return `на сьогодні досить, ще ${n} картки чекають на завтра`;
  return `на сьогодні досить, ще ${n} карток чекають на завтра`;
};
const reducedMotion = () => window.matchMedia("(prefers-reduced-motion: reduce)").matches;
const wait = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

type Props = {
  api: Api;
  deckId: string;
  onError: (error: unknown) => void;
  onEmpty: () => void;
};

export function ReviewView({ api, deckId, onError, onEmpty }: Props) {
  const [session, setSession] = useState<ReviewSession | null>(null);
  const [revealed, setRevealed] = useState(false);
  const [busy, setBusy] = useState(false);
  const [exit, setExit] = useState<"left" | "right" | null>(null);
  const [shuffling, setShuffling] = useState(false);
  const [confirmRestart, setConfirmRestart] = useState(false);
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

  const show = useCallback((next: ReviewSession) => {
    setSession(next);
    setRevealed(false);
  }, []);

  const reload = useCallback(async () => {
    try {
      show(await api.review.session.get(deckId));
    } catch (e) {
      onError(e);
    }
  }, [api, deckId, onError, show]);

  useEffect(() => {
    setSession(null);
    setRevealed(false);
    setExit(null);
    void reload();
  }, [reload]);

  const run = useCallback(
    async (action: () => Promise<ReviewSession>) => {
      if (busy) return;
      setBusy(true);
      try {
        show(await action());
      } catch (e) {
        if (e instanceof ApiError && e.status === 409) await reload();
        else onError(e);
      } finally {
        setBusy(false);
      }
    },
    [busy, onError, reload, show],
  );

  const current = session?.cards[0];

  const answer = useCallback(
    async (grade: Grade) => {
      if (!current || busy || shuffling) return;
      setBusy(true);
      setExit(EXIT_SIDE[grade]);
      try {
        const [next] = await Promise.all([
          api.review.session.answer(deckId, current.id, grade),
          wait(reducedMotion() ? 0 : EXIT_MS),
        ]);
        show(next);
      } catch (e) {
        if (e instanceof ApiError && e.status === 409) await reload();
        else onError(e);
      } finally {
        setDx(0);
        setExit(null);
        setBusy(false);
      }
    },
    [api, busy, current, deckId, onError, reload, show, shuffling],
  );

  const undo = useCallback(() => {
    if (!session?.canUndo || shuffling) return;
    void run(() => api.review.session.undo(deckId));
  }, [api, deckId, run, session, shuffling]);

  const checkMore = () => {
    void run(async () => {
      const next = await api.review.session.round(deckId);
      if (next.cards.length > 1) playShuffle();
      return next;
    });
  };

  const shuffle = () => {
    if (!session || busy) return;
    void run(async () => {
      const next = await api.review.session.shuffle(deckId);
      playShuffle();
      return next;
    });
  };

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

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement) return;
      if (confirmRestart || shuffling) return;
      if (isUndoKey(e)) {
        if (!session?.canUndo) return;
        e.preventDefault();
        undo();
        return;
      }
      if (e.ctrlKey || e.metaKey || e.altKey || !current) return;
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
  }, [revealed, answer, current, shuffling, session, undo, confirmRestart]);

  if (!session) return <p className="empty">завантаження…</p>;

  const undoButton = session.canUndo && (
    <button className="link icon-only" onClick={undo} disabled={busy || shuffling} aria-label="скасувати останню відповідь" title="скасувати останню відповідь (Backspace)">
      <Icon name="undo" size={16} />
    </button>
  );

  const restartDialog = confirmRestart && (
    <ConfirmDialog
      title="Почати знову?"
      text={`Відповіді цього проходу (${session.reviewed}) буде скасовано, а картки повернуться до стану перед ним.`}
      confirm="почати знову"
      onClose={() => setConfirmRestart(false)}
      onConfirm={async () => {
        show(await api.review.session.restart(deckId));
        setConfirmRestart(false);
      }}
    />
  );

  if (!current) {
    const waiting =
      session.kind === "due" && session.waiting > 0 ? (
        <p className="muted small">{waitingNote(session.waiting)}</p>
      ) : null;
    if (session.reviewed === 0) {
      return (
        <div className="empty">
          <p>{session.kind === "round" ? "У цьому наборі ще немає карток." : "На зараз нічого повторювати."}</p>
          {waiting}
          <div className="empty-actions">
            {session.kind === "due" && (
              <button className="primary" onClick={checkMore} disabled={busy}>
                перевірити ще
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
        {waiting}
        <div className="empty-actions done-actions">
          {undoButton}
          <button className="primary" onClick={checkMore} disabled={busy}>
            перевірити ще
          </button>
        </div>
      </div>
    );
  }

  const depth = pileDepth(session.due + session.new + session.repeats);
  const progress = sessionProgress(session);
  const cardClass = ["flashcard", revealed && "flipped", exit && `exit-${exit}`].filter(Boolean).join(" ");
  const pull = Math.min(1, Math.abs(dx) / 120);

  return (
    <section className="review">
      <div className="review-head">
        <dl className="counters">
          <div className="counter">
            <dt>залишилось</dt>
            <dd>{session.due + session.new}</dd>
          </div>
          {session.repeats > 0 && (
            <div className="counter">
              <dt>не знаю</dt>
              <dd>{session.repeats}</dd>
            </div>
          )}
        </dl>
        <div className="review-tools">
          {undoButton}
          <button className="link" onClick={shuffle} disabled={busy || shuffling || session.due + session.new + session.repeats < 2}>
            перемішати
          </button>
          {session.canUndo && (
            <button className="link" onClick={() => setConfirmRestart(true)} disabled={busy || shuffling}>
              почати знову
            </button>
          )}
        </div>
      </div>
      {restartDialog}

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
              не знаю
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
