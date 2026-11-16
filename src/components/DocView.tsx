import { useEffect, useRef, useState, type ReactNode } from "react";
import type { Api, Doc, InlineNode, Params } from "../lib/api";
import { spokenText, voiceBlock } from "../lib/content";
import { Icon } from "./Modal";

type Katex = typeof import("katex").default;
type Hljs = typeof import("highlight.js/lib/core").default;

let katexLoad: Promise<Katex> | null = null;
let hljsLoad: Promise<Hljs> | null = null;

function loadKatex(): Promise<Katex> {
  katexLoad ??= Promise.all([import("katex"), import("katex/dist/katex.min.css")]).then(([m]) => m.default);
  return katexLoad;
}

function loadHljs(): Promise<Hljs> {
  hljsLoad ??= (async () => {
    const core = (await import("highlight.js/lib/core")).default;
    const langs = await Promise.all([
      import("highlight.js/lib/languages/go"),
      import("highlight.js/lib/languages/javascript"),
      import("highlight.js/lib/languages/typescript"),
      import("highlight.js/lib/languages/python"),
      import("highlight.js/lib/languages/java"),
      import("highlight.js/lib/languages/kotlin"),
      import("highlight.js/lib/languages/swift"),
      import("highlight.js/lib/languages/c"),
      import("highlight.js/lib/languages/cpp"),
      import("highlight.js/lib/languages/csharp"),
      import("highlight.js/lib/languages/rust"),
      import("highlight.js/lib/languages/php"),
      import("highlight.js/lib/languages/ruby"),
      import("highlight.js/lib/languages/sql"),
      import("highlight.js/lib/languages/bash"),
      import("highlight.js/lib/languages/json"),
      import("highlight.js/lib/languages/yaml"),
      import("highlight.js/lib/languages/xml"),
      import("highlight.js/lib/languages/css"),
      import("highlight.js/lib/languages/markdown"),
    ]);
    const names = ["go", "javascript", "typescript", "python", "java", "kotlin", "swift", "c", "cpp", "csharp", "rust", "php", "ruby", "sql", "bash", "json", "yaml", "xml", "css", "markdown"];
    langs.forEach((m, i) => core.registerLanguage(names[i]!, m.default));
    return core;
  })();
  return hljsLoad;
}

const str = (params: Params, name: string): string => {
  const v = params[name];
  return typeof v === "string" ? v : "";
};

export function MathView({ latex, display }: { latex: string; display: boolean }) {
  const [html, setHtml] = useState<string | null>(null);
  useEffect(() => {
    let cancelled = false;
    loadKatex()
      .then((katex) => {
        if (cancelled) return;
        setHtml(
          katex.renderToString(latex, {
            displayMode: display,
            throwOnError: false,
            trust: false,
            strict: "ignore",
            maxSize: 20,
            maxExpand: 500,
            output: "htmlAndMathml",
          }),
        );
      })
      .catch(() => !cancelled && setHtml(null));
    return () => {
      cancelled = true;
    };
  }, [latex, display]);
  const Tag = display ? "div" : "span";
  if (html === null) return <Tag className={display ? "math math-block" : "math"}>{latex}</Tag>;
  return <Tag className={display ? "math math-block" : "math"} dangerouslySetInnerHTML={{ __html: html }} />;
}

export function CodeView({ code, language }: { code: string; language: string }) {
  const [html, setHtml] = useState<string | null>(null);
  useEffect(() => {
    if (!language || language === "plain") {
      setHtml(null);
      return;
    }
    let cancelled = false;
    loadHljs()
      .then((hljs) => {
        if (!cancelled && hljs.getLanguage(language)) setHtml(hljs.highlight(code, { language, ignoreIllegals: true }).value);
      })
      .catch(() => undefined);
    return () => {
      cancelled = true;
    };
  }, [code, language]);
  return (
    <pre className="code-block" data-language={language}>
      {html === null ? <code>{code}</code> : <code className="hljs" dangerouslySetInnerHTML={{ __html: html }} />}
    </pre>
  );
}

type SpeakProps = {
  api: Api;
  text: string;
  voice?: string;
  subject?: string;
  autoplay?: boolean;
  label?: string;
  compact?: boolean;
};

export function SpeakButton({ api, text, voice, subject, autoplay, label = "озвучити", compact }: SpeakProps) {
  const [state, setState] = useState<"idle" | "loading" | "playing">("idle");
  const [error, setError] = useState<string | null>(null);
  const audio = useRef<HTMLAudioElement | null>(null);
  const started = useRef(false);

  const play = async () => {
    if (!text.trim()) return;
    if (state === "playing") {
      audio.current?.pause();
      setState("idle");
      return;
    }
    setState("loading");
    setError(null);
    try {
      const { clip } = await api.audio.speak({ text, voice: voice || undefined, subject });
      const el = new Audio(clip.url);
      audio.current = el;
      el.onended = () => setState("idle");
      el.onerror = () => setState("idle");
      await el.play();
      setState("playing");
    } catch (e) {
      setState("idle");
      setError(e instanceof Error ? e.message : String(e));
    }
  };

  useEffect(() => {
    if (autoplay && !started.current) {
      started.current = true;
      void play();
    }
    return () => audio.current?.pause();
  }, []);

  if (compact) {
    return (
      <button
        type="button"
        className={state === "playing" ? "speak-icon active" : "speak-icon"}
        disabled={state === "loading" || !text.trim()}
        onClick={(e) => {
          e.stopPropagation();
          void play();
        }}
        title={error ?? label}
        aria-label={label}
      >
        {state === "loading" ? <span className="spinner" /> : <Icon name={state === "playing" ? "stop" : "speaker"} size={16} />}
      </button>
    );
  }

  return (
    <span className="speak">
      <button
        type="button"
        className={state === "playing" ? "link speak-button active" : "link speak-button"}
        disabled={state === "loading" || !text.trim()}
        onClick={(e) => {
          e.stopPropagation();
          void play();
        }}
        title={error ?? label}
        aria-label={label}
      >
        {state === "loading" ? "…" : state === "playing" ? "■ стоп" : "▶ " + label}
      </button>
      {error && <span className="form-error small">{error}</span>}
    </span>
  );
}

export type DocViewProps = {
  doc: Doc;
  reveal?: boolean;
  speech?: { api: Api; subject?: string; autoplay?: boolean } | null;
  className?: string;
};

export function DocView({ doc, reveal = true, speech, className }: DocViewProps) {
  const voice = voiceBlock(doc);
  return (
    <div className={className ? `doc ${className}` : "doc"}>
      {doc.blocks.map((block, i) => {
        if (block.type === "paragraph") {
          return (
            <p key={i} className="doc-paragraph">
              {block.content.map((node, j) => (
                <Inline key={j} node={node} reveal={reveal} />
              ))}
            </p>
          );
        }
        switch (block.plugin) {
          case "math":
            return <MathView key={i} latex={str(block.params, "latex")} display />;
          case "code":
            return <CodeView key={i} code={str(block.params, "code")} language={str(block.params, "language")} />;
          case "voice":
            if (!speech) return null;
            return (
              <div key={i} className="doc-voice">
                <SpeakButton
                  api={speech.api}
                  text={voice?.text || spokenText(doc)}
                  voice={voice?.voice}
                  subject={speech.subject}
                  autoplay={speech.autoplay && voice?.autoplay}
                />
              </div>
            );
          default:
            return (
              <p key={i} className="plugin-missing">
                плагін «{block.plugin}» недоступний
              </p>
            );
        }
      })}
    </div>
  );
}

function Inline({ node, reveal }: { node: InlineNode; reveal: boolean }): ReactNode {
  if (node.type === "text") return node.text;
  switch (node.plugin) {
    case "math":
      return <MathView latex={str(node.params, "latex")} display={false} />;
    case "cloze":
      return reveal ? (
        <mark className="cloze revealed">{str(node.params, "answer")}</mark>
      ) : (
        <span className="cloze">{str(node.params, "hint") || "…"}</span>
      );
    default:
      return <span className="plugin-missing">[{node.plugin}]</span>;
  }
}

export function SideSpeak({ api, doc, subject, label, autoplay }: { api: Api; doc: Doc; subject: string; label: string; autoplay?: boolean }) {
  const voice = voiceBlock(doc);
  const text = voice?.text || spokenText(doc);
  if (!text.trim()) return null;
  return <SpeakButton key={subject} api={api} text={text} voice={voice?.voice} subject={subject} label={label} autoplay={autoplay && voice?.autoplay} compact />;
}
