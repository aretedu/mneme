import { useEffect, useMemo, useRef, useState } from "react";
import { ApiError, type Api, type AssistantMessage, type AssistantStatus } from "../lib/api";
import { diffLines, diffStats, hunks } from "../lib/diff";
import { newLinks, splitByLinks } from "../lib/links";
import { exhaustedHint, useAiUsage } from "../lib/usage";
import { AiUsageMeter } from "./AiUsageMeter";

type Props = {
  api: Api;
  mode: "edit" | "import";
  document: string;
  onApply: (next: string) => void;
};

type Entry = AssistantMessage & { note?: string };

export function AssistantPanel({ api, mode, document, onApply }: Props) {
  const [status, setStatus] = useState<AssistantStatus | null>(null);
  const [open, setOpen] = useState(false);
  const [entries, setEntries] = useState<Entry[]>([]);
  const [draft, setDraft] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [proposal, setProposal] = useState<string | null>(null);
  const log = useRef<HTMLDivElement>(null);
  const { usage, refresh } = useAiUsage(api, status?.enabled === true);
  const spent = usage?.exhausted === true;

  useEffect(() => {
    let cancelled = false;
    api.assistant
      .status()
      .then((s) => !cancelled && setStatus(s))
      .catch(() => !cancelled && setStatus(null));
    return () => {
      cancelled = true;
    };
  }, [api]);

  useEffect(() => {
    log.current?.scrollTo({ top: log.current.scrollHeight });
  }, [entries, proposal]);

  if (!status?.enabled) return null;

  const send = async () => {
    const text = draft.trim();
    if (!text || busy || spent) return;
    const history: Entry[] = [...entries, { role: "user", text }];
    setEntries(history);
    setDraft("");
    setBusy(true);
    setError(null);
    setProposal(null);
    try {
      const answer = await api.assistant.ask(
        mode,
        document,
        history.slice(-20).map(({ role, text }) => ({ role, text })),
      );
      setEntries([...history, { role: "model", text: answer.reply || "Готово." }]);
      if (answer.document && answer.document !== document) setProposal(answer.document);
    } catch (e) {
      setError(e instanceof ApiError && e.status === 429 ? "ШІ на сьогодні вичерпано." : e instanceof Error ? e.message : String(e));
      setEntries(entries);
      setDraft(text);
    } finally {
      setBusy(false);
      refresh();
    }
  };

  const decide = (apply: boolean) => {
    if (proposal === null) return;
    if (apply) onApply(proposal);
    setEntries((list) => [...list.slice(0, -1), { ...list[list.length - 1]!, note: apply ? "зміни застосовано в редакторі" : "зміни відхилено" }]);
    setProposal(null);
  };

  return (
    <div className={open ? "assistant open" : "assistant"}>
      <button className="assistant-toggle" aria-expanded={open} onClick={() => setOpen(!open)}>
        <span className="assistant-spark" aria-hidden="true">
          ✦
        </span>
        Помічник ШІ
        <AiUsageMeter usage={usage} />
      </button>
      {open && (
        <div className="assistant-body">
          <p className="muted small assistant-privacy">
            {status.provider === "gemini"
              ? "Повідомлення й поточний JSON надсилаються в Google Gemini. На безкоштовному тарифі Google може використовувати їх для покращення моделей, тож не надсилайте особистого."
              : "Повідомлення й поточний JSON надсилаються в Anthropic Claude, а повідомлення ще й на перевірку в Jev (TypeSafe). Вони не тренують моделі на цих даних, але все одно не надсилайте особистого."}
          </p>
          <div className="assistant-log" ref={log}>
            {entries.length === 0 && (
              <p className="muted small">
                {mode === "import" ? "Опишіть набір: тему, мову, кількість карток. Можна вставити текст, з якого зробити картки." : "Попросіть змінити набір: «додай 10 карток про …», «виправ помилки у відповідях», «переклади питання англійською»."}
              </p>
            )}
            {entries.map((entry, i) => (
              <div key={i} className={`bubble ${entry.role}`}>
                <p>{entry.text}</p>
                {entry.note && <p className="bubble-note">{entry.note}</p>}
              </div>
            ))}
            {busy && <div className="bubble model typing">думаю…</div>}
            {proposal !== null && <Proposal before={document} after={proposal} said={entries.filter((e) => e.role === "user").map((e) => e.text)} mode={mode} onDecide={decide} />}
          </div>
          {error && <p className="form-error">{error}</p>}
          <div className="assistant-input">
            <textarea
              className="field"
              rows={2}
              value={draft}
              maxLength={4000}
              placeholder={spent && usage ? exhaustedHint(usage) : "напишіть, що зробити з набором"}
              disabled={busy || spent}
              onChange={(e) => setDraft(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter" && !e.shiftKey) {
                  e.preventDefault();
                  void send();
                }
              }}
              aria-label="повідомлення помічнику"
            />
            <button className="primary" disabled={busy || !draft.trim() || spent} onClick={() => void send()}>
              надіслати
            </button>
          </div>
        </div>
      )}
    </div>
  );
}

function Proposal({ before, after, said, mode, onDecide }: { before: string; after: string; said: string[]; mode: "edit" | "import"; onDecide: (apply: boolean) => void }) {
  const lines = useMemo(() => diffLines(before, after), [before, after]);
  const fresh = useMemo(() => newLinks(before, after, said), [before, after, said]);
  const stats = diffStats(lines);
  const parts = useMemo(() => hunks(lines), [lines]);

  return (
    <div className="proposal">
      <div className="proposal-head">
        <strong>Пропоновані зміни</strong>
        <span className="diff-stat add">+{stats.added}</span>
        <span className="diff-stat del">−{stats.removed}</span>
      </div>
      {fresh.length > 0 && (
        <div className="form-error" role="alert">
          <p>ШІ додав посилання, яких не було ні в тексті, ні у ваших повідомленнях. mneme завантажить ці адреси під час збереження, тож перевірте їх перед застосуванням:</p>
          <ul>
            {fresh.map((l) => (
              <li key={l} className="mono">
                {l}
              </li>
            ))}
          </ul>
        </div>
      )}
      <div className="diff" role="table" aria-label="різниця між поточним і запропонованим JSON">
        {parts.map((part, i) => (
          <div key={i}>
            {part.hiddenBefore > 0 && <div className="diff-gap">··· {part.hiddenBefore} без змін</div>}
            {part.lines.map((line, j) => (
              <div key={j} className={`diff-line ${line.kind}`} role="row">
                <span className="diff-num">{line.oldLine ?? ""}</span>
                <span className="diff-num">{line.newLine ?? ""}</span>
                <span className="diff-mark">{line.kind === "add" ? "+" : line.kind === "del" ? "−" : " "}</span>
                <span className="diff-text">
                  {line.kind === "add" ? splitByLinks(line.text, fresh).map((p, k) => (p.link ? <mark key={k}>{p.text}</mark> : p.text)) : line.text}
                </span>
              </div>
            ))}
          </div>
        ))}
      </div>
      <p className="muted small">
        {mode === "edit" ? "Застосування лише оновить текст у редакторі; у набір зміни потраплять після «переглянути зміни» і «застосувати»." : "Застосування оновить текст для імпорту; набір з'явиться після «створити набір»."}
      </p>
      <div className="row">
        <button className="ghost" onClick={() => onDecide(false)}>
          відхилити
        </button>
        <button className="primary" onClick={() => onDecide(true)}>
          застосувати в редакторі
        </button>
      </div>
    </div>
  );
}
