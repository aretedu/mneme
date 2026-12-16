import { signInUrl } from "../lib/api";
import { Atmosphere } from "./Atmosphere";
import { Icon } from "./Modal";

type Props = {
  error: string | null;
};

export function SignIn({ error }: Props) {
  const returnTo = window.location.pathname + window.location.search;

  return (
    <div className="sign-in">
      <Atmosphere />
      <header className="sign-in-top">
        <span className="brand">
          <span className="emblem">
            <Icon name="deck" size={16} />
          </span>
          mneme
        </span>
      </header>
      <section className="sign-in-hero">
        <h1 className="sign-in-title">Запам'ятовуй те, що вивчаєш</h1>
        <p className="sign-in-lead">Створи картки або візьми готовий набір. mneme нагадає повторити саме тоді, коли починаєш забувати.</p>
        {error && (
          <p className="notice" role="alert">
            {error}
          </p>
        )}
        <a className="primary large" href={signInUrl(returnTo)}>
          Увійти через Google
        </a>
      </section>
      <ul className="sign-in-proof" aria-label="що можна вчити">
        <li>
          <span className="sign-in-stage" aria-hidden>
            <span className="sign-in-card">
              <span className="sign-in-front">(sin x)′</span>
              <span className="sign-in-back">cos x</span>
            </span>
          </span>
          <span className="sign-in-caption">Формули</span>
        </li>
        <li>
          <span className="sign-in-stage" aria-hidden>
            <span className="sign-in-card">
              <span className="sign-in-front mono">len([1, 2, 3])</span>
              <span className="sign-in-back mono">3</span>
            </span>
          </span>
          <span className="sign-in-caption">Код</span>
        </li>
        <li>
          <span className="sign-in-stage" aria-hidden>
            <span className="sign-in-card">
              <span className="sign-in-front">
                Столиця Австралії — <span className="cloze">?</span>
              </span>
              <span className="sign-in-back">Канберра</span>
            </span>
          </span>
          <span className="sign-in-caption">Пропуски</span>
        </li>
      </ul>
    </div>
  );
}
