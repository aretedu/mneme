import { useCallback, useEffect, useState } from "react";
import type { Card } from "../lib/api";
import { shuffle } from "../lib/shuffle";

type Props = {
  cards: Card[];
  loading: boolean;
  onEmpty: () => void;
};

export function ReviewView({ cards, loading, onEmpty }: Props) {
  const [queue, setQueue] = useState<Card[]>(() => shuffle(cards));
  const [revealed, setRevealed] = useState(false);
  const [known, setKnown] = useState(0);

  const restart = useCallback(() => {
    setQueue(shuffle(cards));
    setRevealed(false);
    setKnown(0);
  }, [cards]);

  useEffect(restart, [restart]);

  const current = queue[0];

  const answer = useCallback(
    (remembered: boolean) => {
      if (!current) return;
      setRevealed(false);
      if (remembered) {
        setKnown((k) => k + 1);
        setQueue((q) => q.slice(1));
      } else {
        // put it back a few cards later
        setQueue((q) => {
          const rest = q.slice(1);
          const at = Math.min(rest.length, 3);
          return [...rest.slice(0, at), current, ...rest.slice(at)];
        });
      }
    },
    [current],
  );

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement) return;
      if (e.key === " " || e.key === "Enter") {
        e.preventDefault();
        if (!revealed) setRevealed(true);
        else answer(true);
      } else if (revealed && (e.key === "1" || e.key === "ArrowLeft")) {
        answer(false);
      } else if (revealed && (e.key === "2" || e.key === "ArrowRight")) {
        answer(true);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [revealed, answer]);

  if (loading) return <p className="empty">завантаження…</p>;

  if (cards.length === 0) {
    return (
      <div className="empty">
        <p>Немає карток для повторення.</p>
        <button className="ghost" onClick={onEmpty}>
          додати картки
        </button>
      </div>
    );
  }

  if (!current) {
    return (
      <div className="done">
        <p className="done-title">Готово</p>
        <p className="muted">
          {known} з {cards.length}
        </p>
        <button className="primary" onClick={restart}>
          ще раз
        </button>
      </div>
    );
  }

  const progress = known / cards.length;

  return (
    <section className="review">
      <div className="progress" aria-hidden>
        <div className="progress-fill" style={{ width: `${progress * 100}%` }} />
      </div>
      <p className="muted small">
        {known} / {cards.length}
      </p>

      <button
        className={revealed ? "flash revealed" : "flash"}
        onClick={() => setRevealed((r) => !r)}
        aria-label={revealed ? "сховати відповідь" : "показати відповідь"}
      >
        <span className="flash-title">{current.title}</span>
        {revealed ? (
          <span className="flash-content">{current.content}</span>
        ) : (
          <span className="hint">натисніть або пробіл</span>
        )}
      </button>

      <div className={revealed ? "answers" : "answers hidden"}>
        <button className="ghost" onClick={() => answer(false)} disabled={!revealed}>
          ще не пам'ятаю <kbd>1</kbd>
        </button>
        <button className="primary" onClick={() => answer(true)} disabled={!revealed}>
          пам'ятаю <kbd>2</kbd>
        </button>
      </div>
    </section>
  );
}
