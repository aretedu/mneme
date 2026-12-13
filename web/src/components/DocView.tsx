import { useEffect, useState, type ReactNode } from "react";
import type { Doc, InlineNode, Params } from "../lib/api";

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

export type DocViewProps = {
  doc: Doc;
  reveal?: boolean;
  className?: string;
};

export function DocView({ doc, reveal = true, className }: DocViewProps) {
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
