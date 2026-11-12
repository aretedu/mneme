import { signInUrl } from "../lib/api";

type Props = {
  error: string | null;
};

export function SignIn({ error }: Props) {
  const returnTo = window.location.pathname + window.location.search;

  return (
    <section className="sign-in">
      <h1 className="sign-in-title">
        <LiquidWordmark />
      </h1>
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

// The one loud moment of the UI: the wordmark filled with slowly drifting
// liquid silver. The texture is SVG turbulence banded into black/white flows,
// clipped to the letters; the drift is a CSS transform, so reduced motion stops it.
function LiquidWordmark() {
  return (
    <svg className="wordmark" viewBox="0 0 520 200" role="img" aria-label="mneme">
      <defs>
        <filter id="liquid-silver" x="0" y="0" width="100%" height="100%" colorInterpolationFilters="sRGB">
          <feTurbulence type="fractalNoise" baseFrequency="0.0045 0.011" numOctaves="2" seed="11" />
          <feColorMatrix
            type="matrix"
            values="1 0 0 0 0  1 0 0 0 0  1 0 0 0 0  0 0 0 0 1"
          />
          <feComponentTransfer>
            <feFuncR type="table" tableValues="0.08 0.95 0.35 0.98 0.12 0.88 0.4" />
            <feFuncG type="table" tableValues="0.09 0.96 0.37 0.99 0.13 0.9 0.42" />
            <feFuncB type="table" tableValues="0.1 0.97 0.4 1 0.15 0.92 0.45" />
          </feComponentTransfer>
          <feGaussianBlur stdDeviation="1.2" />
        </filter>
        <clipPath id="wordmark-letters">
          <text x="50%" y="168" textAnchor="middle" className="wordmark-text">
            mneme
          </text>
        </clipPath>
      </defs>
      <g clipPath="url(#wordmark-letters)">
        <rect className="wordmark-metal" x="-520" y="-100" width="1560" height="400" filter="url(#liquid-silver)" />
      </g>
    </svg>
  );
}
