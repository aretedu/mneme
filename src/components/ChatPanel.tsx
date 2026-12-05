import { useCallback, useEffect, useRef, useState } from "react";
import { ApiError, type Api, type ChatMessage, type ChatPending, type ChatReply, type ChatStatus } from "../lib/api";
import { chatPage, expired, pendingQuestion } from "../lib/chat";
import { linkProps, type Route } from "../lib/route";

const APP_VERSION = import.meta.env.VITE_APP_VERSION || import.meta.env.MODE;

type Entry = ChatMessage & { pending?: ChatPending; note?: string; suggestions?: string[] };

export function useChatStatus(api: Api) {
  const [status, setStatus] = useState<ChatStatus | null | undefined>(undefined);

  useEffect(() => {
    let cancelled = false;
    api.chat
      .status()
      .then((s) => !cancelled && setStatus(s))
      .catch(() => !cancelled && setStatus(null));
    return () => {
      cancelled = true;
    };
  }, [api]);

  const spend = useCallback(() => setStatus((s) => (s ? { ...s, remaining: Math.max(0, s.remaining - 1) } : s)), []);
  return { status, spend };
}

type Props = {
  api: Api;
  route: Route;
  status: ChatStatus;
  onSpend: () => void;
  variant: "page" | "popover";
  onClose?: () => void;
};

export function ChatPanel({ api, route, status, onSpend, variant, onClose }: Props) {
  const [entries, setEntries] = useState<Entry[]>([]);
  const [conversationId, setConversationId] = useState<string | null>(null);
  const [fresh, setFresh] = useState(false);
  const [draft, setDraft] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [loaded, setLoaded] = useState(false);
  const log = useRef<HTMLDivElement>(null);
  const input = useRef<HTMLTextAreaElement>(null);
  const full = linkProps({ page: "assistant" });

  useEffect(() => {
    let cancelled = false;
    api.chat
      .history()
      .then((h) => {
        if (cancelled) return;
        setConversationId((current) => current ?? h.conversationId);
        setEntries((list) => [...h.messages.filter((m) => !list.some((x) => x.id === m.id)), ...list]);
      })
      .catch(() => undefined)
      .finally(() => !cancelled && setLoaded(true));
    return () => {
      cancelled = true;
    };
  }, [api]);

  useEffect(() => {
    log.current?.scrollTo({ top: log.current.scrollHeight });
  }, [entries, busy]);

  useEffect(() => {
    if (variant === "popover") input.current?.focus();
  }, [variant]);

  const absorb = (reply: ChatReply) => {
    setConversationId(reply.conversationId);
    setEntries((list) => [
      ...list,
      { ...reply.reply, pending: reply.pending, note: reply.reported ? "передано розробникам" : undefined, suggestions: reply.suggestions },
    ]);
  };

  const send = async (picked?: string) => {
    const text = (picked ?? draft).trim();
    if (!text || busy || status.remaining === 0) return;
    const local: Entry = { id: `local-${Date.now()}`, role: "user", text, createdAt: new Date().toISOString() };
    setEntries((list) => [...list, local]);
    setDraft("");
    setBusy(true);
    setError(null);
    try {
      const reply = await api.chat.send({
        conversationId: fresh ? null : conversationId,
        new: fresh,
        text,
        page: chatPage(route),
        clientErrors: api.chat.recentFailures(),
        appVersion: APP_VERSION,
      });
      setFresh(false);
      onSpend();
      absorb(reply);
    } catch (e) {
      setEntries((list) => list.filter((x) => x.id !== local.id));
      if (picked === undefined) setDraft(text);
      setError(e instanceof ApiError && e.status === 503 ? "Асистент зараз недоступний. Спробуйте за хвилину." : e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };

  const decide = async (entry: Entry, approve: boolean) => {
    if (!entry.pending || busy) return;
    setBusy(true);
    setError(null);
    try {
      const reply = await api.chat.decide(entry.pending.id, approve);
      setEntries((list) => list.map((x) => (x.id === entry.id ? { ...x, pending: undefined } : x)));
      absorb(reply);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };

  const last = entries.at(-1);

  const restart = () => {
    setEntries([]);
    setFresh(true);
    setError(null);
    input.current?.focus();
  };

  return (
    <section className={`chat chat-${variant}`} aria-label="асистент">
      <header className="chat-head">
        <div className="chat-title">
          <strong>Асистент</strong>
          <span className="muted small">
            {status.remaining} з {status.daily} на сьогодні
          </span>
        </div>
        <div className="chat-tools">
          {entries.length > 0 && (
            <button className="link small" onClick={restart}>
              нова розмова
            </button>
          )}
          {variant === "popover" && (
            <a
              className="link small"
              href={full.href}
              onClick={(e) => {
                full.onClick(e);
                onClose?.();
              }}
            >
              на всю сторінку
            </a>
          )}
          {onClose && (
            <button className="icon-button chat-close" aria-label="закрити чат" onClick={onClose}>
              ×
            </button>
          )}
        </div>
      </header>

      <div className="chat-log" ref={log} aria-live="polite">
        {loaded && entries.length === 0 && (
          <div className="chat-hello muted small">
            <p>Напишіть, що зробити або що пішло не так.</p>
            <p>
              {status.actions ? "«Створи набір з неправильних дієслів», «додай у „Слова“ картку cat — кіт», " : ""}
              «кнопка „зберегти“ нічого не робить», «не можу видалити набір».
            </p>
          </div>
        )}
        {entries.map((entry) => (
          <div key={entry.id} className={`bubble ${entry.role === "user" ? "user" : "model"}`}>
            <p>{entry.text}</p>
            {entry.note && <p className="bubble-note">{entry.note}</p>}
            {entry.pending && <PendingAction pending={entry.pending} busy={busy} onDecide={(approve) => void decide(entry, approve)} />}
          </div>
        ))}
        {!busy && last?.role === "assistant" && last.suggestions && last.suggestions.length > 0 && status.remaining > 0 && (
          <div className="choices chat-suggestions" aria-label="підказки">
            {last.suggestions.map((s) => (
              <button key={s} className="chip" onClick={() => void send(s)}>
                {s}
              </button>
            ))}
          </div>
        )}
        {busy && <div className="bubble model typing">думаю…</div>}
      </div>

      {error && <p className="form-error">{error}</p>}
      <div className="assistant-input">
        <textarea
          ref={input}
          className="field"
          rows={2}
          value={draft}
          maxLength={2000}
          placeholder={status.remaining === 0 ? "на сьогодні повідомлення закінчились" : "повідомлення асистенту"}
          disabled={busy || status.remaining === 0}
          onChange={(e) => setDraft(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter" && !e.shiftKey) {
              e.preventDefault();
              void send();
            }
            if (e.key === "Escape" && onClose) onClose();
          }}
          aria-label="повідомлення асистенту"
        />
        <button className="primary" disabled={busy || !draft.trim() || status.remaining === 0} onClick={() => void send()}>
          надіслати
        </button>
      </div>
      <p className="muted small chat-privacy">
        Повідомлення обробляють TypeSafe AI і Anthropic у США. Не пишіть паролів і особистого.
        {status.developer && (
          <>
            {" "}
            <a className="link" {...linkProps({ page: "reports", id: null })}>
              звернення
            </a>
          </>
        )}
      </p>
    </section>
  );
}

function PendingAction({ pending, busy, onDecide }: { pending: ChatPending; busy: boolean; onDecide: (approve: boolean) => void }) {
  const [now, setNow] = useState(() => new Date());

  useEffect(() => {
    const timer = window.setInterval(() => setNow(new Date()), 15_000);
    return () => window.clearInterval(timer);
  }, []);

  if (expired(pending, now)) return <p className="bubble-note">час на підтвердження минув</p>;

  return (
    <div className="chat-confirm">
      <p>
        <strong>{pendingQuestion(pending)}</strong>
      </p>
      {pending.questions && pending.questions.length > 0 && (
        <ul className="chat-confirm-list">
          {pending.questions.slice(0, 10).map((q, i) => (
            <li key={i}>{q}</li>
          ))}
          {pending.questions.length > 10 && <li className="muted">і ще {pending.questions.length - 10}</li>}
        </ul>
      )}
      <div className="row start">
        <button className="primary danger" disabled={busy} onClick={() => onDecide(true)}>
          видалити
        </button>
        <button className="ghost" disabled={busy} onClick={() => onDecide(false)}>
          скасувати
        </button>
      </div>
    </div>
  );
}

export function ChatDock({ api, route }: { api: Api; route: Route }) {
  const { status, spend } = useChatStatus(api);
  const [open, setOpen] = useState(false);
  const root = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    const away = (e: PointerEvent) => {
      if (root.current && !root.current.contains(e.target as Node)) setOpen(false);
    };
    document.addEventListener("pointerdown", away);
    return () => document.removeEventListener("pointerdown", away);
  }, [open]);

  if (!status?.enabled || route.page === "assistant") return null;

  return (
    <div className="chat-dock" ref={root}>
      {open && <ChatPanel api={api} route={route} status={status} onSpend={spend} variant="popover" onClose={() => setOpen(false)} />}
      <button className="chat-toggle" aria-expanded={open} aria-label={open ? "закрити асистента" : "відкрити асистента"} onClick={() => setOpen(!open)}>
        <svg viewBox="0 0 24 24" width="22" height="22" aria-hidden="true">
          <path
            d="M4 5.5A2.5 2.5 0 0 1 6.5 3h11A2.5 2.5 0 0 1 20 5.5v8a2.5 2.5 0 0 1-2.5 2.5H10l-4.2 3.6c-.5.4-1.3.1-1.3-.6V16A2.5 2.5 0 0 1 4 13.5z"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.8"
            strokeLinejoin="round"
          />
        </svg>
      </button>
    </div>
  );
}

export function AssistantPage({ api, route }: { api: Api; route: Route }) {
  const { status, spend } = useChatStatus(api);

  return (
    <section className="stack assistant-page">
      <div className="page-head">
        <h1 className="section-title">Асистент</h1>
      </div>
      {status === undefined ? (
        <p className="empty">завантаження…</p>
      ) : status === null ? (
        <p className="muted">Асистент зараз недоступний. Спробуйте пізніше.</p>
      ) : !status.enabled ? (
        <p className="muted">Асистент зараз вимкнений.</p>
      ) : (
        <ChatPanel api={api} route={route} status={status} onSpend={spend} variant="page" />
      )}
    </section>
  );
}
