import { useCallback, useEffect, useState } from "react";
import type { Api, Grade } from "../lib/api";
import { GRADES, advance, formatInterval, gradeForKey, startSession, type Session } from "../lib/review";

const BATCH = 20;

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

  const load = useCallback(
    async (reviewed: number) => {
      try {
        const queue = await api.review.queue(deckId, BATCH);
        setSession(startSession(queue, reviewed));
      } catch (e) {
        onError(e);
        setSession(startSession({ due: 0, new: 0, newTotal: 0, cards: [] }, reviewed));
      }
    },
    [api, deckId, onError],
  );

  useEffect(() => {
    setSession(null);
    setRevealed(false);
    setLast(null);
    void load(0);
  }, [load]);

  const current = session?.items[0];

  const answer = useCallback(
    async (grade: Grade) => {
      if (!session || !current || busy) return;
      setBusy(true);
      try {
        const state = await api.review.answer(current.id, grade);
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
        setBusy(false);
      }
    },
    [api, busy, current, load, onError, session],
  );

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement) return;
      if (e.ctrlKey || e.metaKey || e.altKey || !current) return;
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
  }, [revealed, answer, current]);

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
        {last && <span className="muted small">попередня: {last}</span>}
      </div>

      <button
        className={revealed ? "flash revealed" : "flash"}
        onClick={() => setRevealed((r) => !r)}
        aria-label={revealed ? "сховати відповідь" : "показати відповідь"}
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
        <span className="flash-title">{current.title}</span>
        {revealed ? (
          <span className="flash-content">{current.content}</span>
        ) : (
          <span className="hint">натисніть або пробіл</span>
        )}
      </button>

      <div className={revealed ? "answers" : "answers hidden"}>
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
