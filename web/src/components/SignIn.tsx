import { useEffect, useRef, useState } from "react";
import { signInUrl } from "../lib/api";
import { Atmosphere } from "./Atmosphere";
import { FadingTitle } from "./FadingTitle";

type Props = {
  error: string | null;
};

const METHODS: { title: string; text: string; ready?: boolean }[] = [
  { title: "Картки", text: "Інтервальні повторення за FSRS, SM-2 чи Лейтнером, формули, код і пропуски.", ready: true },
  { title: "Вірші", text: "Напам'ять строфа за строфою." },
  { title: "Числа", text: "Дати й довгі числа через системи кодування." },
  { title: "Обличчя та імена", text: "Зв'язки між людьми, іменами й фактами." },
  { title: "Палац пам'яті", text: "Інформація, розкладена знайомим маршрутом." },
];

export function SignIn({ error }: Props) {
  const returnTo = window.location.pathname + window.location.search;
  const cta = useRef<HTMLAnchorElement>(null);
  const [docked, setDocked] = useState(false);
  const [scrolled, setScrolled] = useState(false);

  useEffect(() => {
    const el = cta.current;
    if (!el) return;
    const watch = new IntersectionObserver(([entry]) => {
      if (entry) setDocked(!entry.isIntersecting && entry.boundingClientRect.top < 0);
    });
    watch.observe(el);
    const scroll = () => setScrolled(window.scrollY > 4);
    scroll();
    window.addEventListener("scroll", scroll, { passive: true });
    return () => {
      watch.disconnect();
      window.removeEventListener("scroll", scroll);
    };
  }, []);

  return (
    <div className="sign-in">
      <Atmosphere />
      <header className={["sign-in-top", scrolled && "scrolled", docked && "docked"].filter(Boolean).join(" ")}>
        <span className="brand">mneme</span>
        <a className="primary sign-in-dock" href={signInUrl(returnTo)} aria-hidden={!docked} tabIndex={docked ? 0 : -1}>
          Увійти через Google
        </a>
      </header>
      <section className="sign-in-hero">
        <div className="sign-in-copy">
          <FadingTitle className="sign-in-title" text="Платформа для тренування пам'яті" />
          <p className="sign-in-lead">
            mneme збирає методи запам'ятовування в одному місці й підлаштовує повторення під твою пам'ять.
          </p>
          {error && (
            <p className="notice" role="alert">
              {error}
            </p>
          )}
          <a ref={cta} className="primary large" href={signInUrl(returnTo)}>
            Увійти через Google
          </a>
        </div>
      </section>
      <section className="sign-in-methods" aria-labelledby="sign-in-methods">
        <h2 id="sign-in-methods">Методи</h2>
        <ul>
          {METHODS.map((m) => (
            <li key={m.title} className={m.ready ? "ready" : undefined}>
              <span className="sign-in-method-head">
                <strong>{m.title}</strong>
                <span className="sign-in-status">{m.ready ? "доступно" : "незабаром"}</span>
              </span>
              <span>{m.text}</span>
            </li>
          ))}
        </ul>
      </section>
    </div>
  );
}
