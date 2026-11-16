import { signInUrl } from "../lib/api";

type Props = {
  error: string | null;
};

export function SignIn({ error }: Props) {
  const returnTo = window.location.pathname + window.location.search;

  return (
    <section className="sign-in">
      <h1 className="sign-in-title">mneme</h1>
      <p className="sign-in-lead">Картки з інтервальними повтореннями.</p>
      {error && (
        <p className="notice" role="alert">
          {error}
        </p>
      )}
      <a className="primary google" href={signInUrl(returnTo)}>
        Увійти через Google
      </a>
    </section>
  );
}
