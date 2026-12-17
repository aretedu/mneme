import { signInUrl } from "../lib/api";
import { Atmosphere } from "./Atmosphere";
import { Brain } from "./Brain";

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

  return (
    <div className="sign-in">
      <Atmosphere />
      <header className="sign-in-top">
        <span className="brand">mneme</span>
      </header>
      <section className="sign-in-hero">
        <div className="sign-in-copy">
          <h1 className="sign-in-title">Платформа для тренування пам'яті</h1>
          <p className="sign-in-lead">
            mneme збирає методи запам'ятовування в одному місці й підлаштовує повторення під твою пам'ять.
          </p>
          {error && (
            <p className="notice" role="alert">
              {error}
            </p>
          )}
          <a className="primary large" href={signInUrl(returnTo)}>
            Увійти через Google
          </a>
        </div>
        <Brain className="sign-in-brain" />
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
