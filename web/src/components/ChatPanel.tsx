import { useEffect, useRef, useState, type RefObject } from "react";
import { ApiError, type AiUsage, type Api, type AskMode, type ChatConversation, type ChatDeckLink, type ChatMessage, type ChatPending, type ChatReply, type ChatStatus } from "../lib/api";
import {
  ASK_MODES,
  chatPage,
  conversationTitle,
  expired,
  loadAsk,
  loadConversation,
  markPrivacySeen,
  pendingQuestion,
  pickConversation,
  privacySeen,
  replaceConversation,
  saveAsk,
  saveConversation,
  upsertConversation,
} from "../lib/chat";
import { linkProps, type Route } from "../lib/route";
import { exhaustedHint, useAiUsage } from "../lib/usage";
import { AiUsageMeter } from "./AiUsageMeter";
import { Icon } from "./Modal";

const APP_VERSION = import.meta.env.VITE_APP_VERSION || import.meta.env.MODE;

type Entry = ChatMessage & { pending?: ChatPending; note?: string; suggestions?: string[]; decks?: ChatDeckLink[] };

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

  const { usage, refresh } = useAiUsage(api, status?.enabled === true);
  return { status, usage, spend: refresh };
}

type Props = {
  api: Api;
  route: Route;
  status: ChatStatus;
  usage: AiUsage | null;
  onSpend: () => void;
  variant: "page" | "popover";
  onClose?: () => void;
  onChanged?: () => void;
};

function failure(e: unknown): string {
  if (e instanceof ApiError && e.status === 503) return "Асистент зараз недоступний. Спробуйте за хвилину.";
  if (e instanceof ApiError && e.status === 429) return "ШІ на сьогодні вичерпано.";
  return e instanceof Error ? e.message : String(e);
}

export function ChatPanel({ api, route, status, usage, onSpend, variant, onClose, onChanged }: Props) {
  const spent = usage?.exhausted === true;
  const [privacy] = useState(() => !privacySeen());
  const [entries, setEntries] = useState<Entry[]>([]);
  const [conversations, setConversations] = useState<ChatConversation[]>([]);
  const [conversationId, setConversationId] = useState<string | null>(null);
  const [draft, setDraft] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [loaded, setLoaded] = useState(false);
  const [ask, setAsk] = useState(() => loadAsk());
  const [step, setStep] = useState<string | null>(null);
  const stopper = useRef<AbortController | null>(null);
  const opening = useRef(0);
  const log = useRef<HTMLDivElement>(null);
  const input = useRef<HTMLTextAreaElement>(null);
  const full = linkProps({ page: "assistant" });

  const show = (id: string | null) => {
    setConversationId(id);
    saveConversation(id);
  };

  const open = (id: string | null) => {
    const ticket = ++opening.current;
    show(id);
    setEntries([]);
    setError(null);
    if (!id) {
      setLoaded(true);
      return;
    }
    setLoaded(false);
    api.chat
      .messages(id)
      .then((ms) => opening.current === ticket && setEntries(ms))
      .catch((e) => opening.current === ticket && setError(failure(e)))
      .finally(() => opening.current === ticket && setLoaded(true));
  };

  useEffect(() => {
    let cancelled = false;
    api.chat
      .conversations()
      .then((list) => {
        if (cancelled) return;
        setConversations(list);
        open(pickConversation(list, loadConversation()));
      })
      .catch(() => !cancelled && setLoaded(true));
    return () => {
      cancelled = true;
      opening.current++;
    };
  }, [api]);

  useEffect(() => {
    log.current?.scrollTo({ top: log.current.scrollHeight });
  }, [entries, busy]);

  useEffect(() => {
    if (variant === "popover") input.current?.focus();
  }, [variant]);

  useEffect(() => {
    const el = input.current;
    if (!el) return;
    el.style.height = "auto";
    el.style.height = `${Math.min(el.scrollHeight, 200)}px`;
  }, [draft]);

  const absorb = (reply: ChatReply) => {
    show(reply.conversationId);
    setConversations((list) => upsertConversation(list, { id: reply.conversationId, title: reply.title, updatedAt: reply.reply.createdAt }));
    setEntries((list) => [
      ...list,
      { ...reply.reply, pending: reply.pending, note: reply.reported ? "передано розробникам" : undefined, suggestions: reply.suggestions, decks: reply.decks },
    ]);
    if (reply.decks?.length || reply.route === "request" || reply.route === "business_blocked") onChanged?.();
  };

  const recover = (sentTo: string | null, ticket: number) => {
    api.chat
      .conversations()
      .then((list) => {
        setConversations(list);
        const target = sentTo ?? list[0]?.id ?? null;
        if (!target || opening.current !== ticket) return;
        return api.chat.messages(target).then((ms) => {
          if (opening.current !== ticket || ms.length === 0) return;
          show(target);
          setEntries(ms);
        });
      })
      .catch(() => undefined);
  };

  const send = async (picked?: string) => {
    const text = (picked ?? draft).trim();
    if (!text || busy || spent) return;
    const local: Entry = { id: `local-${Date.now()}`, role: "user", text, createdAt: new Date().toISOString() };
    const sentTo = conversationId;
    const ticket = opening.current;
    setEntries((list) => [...list, local]);
    setDraft("");
    markPrivacySeen();
    setBusy(true);
    setError(null);
    setStep(null);
    const controller = new AbortController();
    stopper.current = controller;
    try {
      const reply = await api.chat.stream(
        { conversationId: sentTo, text, page: chatPage(route), clientErrors: api.chat.recentFailures(), appVersion: APP_VERSION, ask },
        (s) => setStep(s.text),
        controller.signal,
      );
      onSpend();
      absorb(reply);
    } catch (e) {
      onSpend();
      if (controller.signal.aborted) {
        setEntries((list) => [...list, { id: `stopped-${Date.now()}`, role: "assistant", text: "Зупинено.", createdAt: new Date().toISOString() }]);
        window.setTimeout(() => recover(sentTo, ticket), 2000);
        return;
      }
      setEntries((list) => list.filter((x) => x.id !== local.id));
      if (picked === undefined) setDraft(text);
      if (e instanceof ApiError && e.status === 404 && sentTo) {
        setConversations((list) => list.filter((c) => c.id !== sentTo));
        show(null);
        setError("Цієї розмови вже немає. Повідомлення піде в нову.");
        return;
      }
      setError(failure(e));
    } finally {
      stopper.current = null;
      setStep(null);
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
      if (approve) onChanged?.();
    } catch (e) {
      setError(failure(e));
    } finally {
      setBusy(false);
      onSpend();
    }
  };

  const create = async () => {
    if (busy) return;
    setError(null);
    try {
      const c = await api.chat.create();
      setConversations((list) => upsertConversation(list, c));
      open(c.id);
      input.current?.focus();
    } catch (e) {
      setError(failure(e));
    }
  };

  const rename = async (id: string, title: string) => {
    setError(null);
    try {
      const c = await api.chat.rename(id, title);
      setConversations((list) => replaceConversation(list, c));
    } catch (e) {
      setError(failure(e));
    }
  };

  const remove = async (id: string) => {
    if (busy) return;
    setError(null);
    try {
      await api.chat.remove(id);
      const rest = conversations.filter((c) => c.id !== id);
      setConversations(rest);
      if (id === conversationId) open(rest[0]?.id ?? null);
    } catch (e) {
      setError(failure(e));
    }
  };

  const last = entries.at(-1);
  const examples = status.actions ? EXAMPLES_ACTIONS : EXAMPLES_REPORT;
  const current = conversations.find((c) => c.id === conversationId);

  const pick = (text: string) => {
    setDraft(text);
    input.current?.focus();
  };

  return (
    <section className={`chat chat-${variant}`} aria-label="асистент">
      {variant === "page" && (
        <ConversationList
          conversations={conversations}
          current={conversationId}
          busy={busy}
          onOpen={(id) => id !== conversationId && open(id)}
          onCreate={() => void create()}
          onRename={(id, title) => void rename(id, title)}
          onRemove={(id) => void remove(id)}
        />
      )}
      <div className="chat-main">
        <header className="chat-head">
          {variant === "popover" && (
            <span className="emblem">
              <Icon name="spark" size={15} />
            </span>
          )}
          <div className="chat-title">
            <ConversationSwitch
              conversations={conversations}
              current={conversationId}
              title={conversationTitle(current)}
              busy={busy}
              onOpen={(id) => id !== conversationId && open(id)}
              onCreate={() => void create()}
            />
            {variant === "popover" ? (
              <AiUsageMeter usage={usage} />
            ) : (
              usage && (
                <span className="chat-usage">
                  <span className="chat-usage-label">ШІ сьогодні</span>
                  <AiUsageMeter usage={usage} />
                </span>
              )
            )}
          </div>
          <div className="chat-tools">
            {variant === "popover" && entries.length > 0 && (
              <button className="chat-tool" onClick={() => void create()} disabled={busy} title="нова розмова" aria-label="нова розмова">
                <Icon name="compose" size={17} />
              </button>
            )}
            {variant === "popover" && (
              <a
                className="chat-tool"
                href={full.href}
                title="на всю сторінку"
                aria-label="на всю сторінку"
                onClick={(e) => {
                  full.onClick(e);
                  onClose?.();
                }}
              >
                <Icon name="expand" size={17} />
              </a>
            )}
            {onClose && (
              <button className="chat-tool" aria-label="закрити чат" title="закрити" onClick={onClose}>
                <Icon name="close" size={17} />
              </button>
            )}
          </div>
        </header>

        <div className="chat-log" ref={log} aria-live="polite">
          {loaded && entries.length === 0 && (
            <div className="chat-hello">
              <span className="emblem big">
                <Icon name="spark" size={24} />
              </span>
              <p className="chat-hello-title">Чим допомогти?</p>
              <p className="chat-hello-text">
                {status.actions
                  ? "Створю набір, додам картки чи розкладу набори по папках. Якщо щось не працює, опишіть, і я передам розробникам."
                  : "Опишіть, що пішло не так, і я передам розробникам."}
              </p>
              <div className="chat-examples">
                {examples.map((e) => (
                  <button key={e} className="chat-example" onClick={() => pick(e)}>
                    {e}
                  </button>
                ))}
              </div>
            </div>
          )}
          {entries.map((entry) =>
            entry.role === "user" ? (
              <div key={entry.id} className="msg user">
                <p>{entry.text}</p>
              </div>
            ) : (
              <div key={entry.id} className="msg model">
                <span className="msg-avatar" aria-hidden>
                  <Icon name="spark" size={13} />
                </span>
                <div className="msg-body">
                  <p>{entry.text}</p>
                  {entry.note && <p className="msg-note">{entry.note}</p>}
                  {entry.decks?.map((d) => (
                    <DeckLink key={d.id} deck={d} onOpen={onClose} />
                  ))}
                  {entry.pending && <PendingAction pending={entry.pending} busy={busy} onDecide={(approve) => void decide(entry, approve)} />}
                </div>
              </div>
            ),
          )}
          {!busy && last?.role === "assistant" && last.suggestions && last.suggestions.length > 0 && !spent && (
            <div className="chat-suggestions" aria-label="підказки">
              {last.suggestions.map((s) => (
                <button key={s} className="chat-example" onClick={() => void send(s)}>
                  {s}
                </button>
              ))}
            </div>
          )}
          {busy && (
            <div className="msg model typing" role="status">
              <span className="msg-avatar" aria-hidden>
                <Icon name="spark" size={13} />
              </span>
              <div className="msg-body">
                <span className="dots" aria-hidden>
                  <i />
                  <i />
                  <i />
                </span>
                <span>{step ? `${step}…` : "думаю…"}</span>
              </div>
            </div>
          )}
        </div>

        <div className="chat-foot">
          {error && <p className="form-error">{error}</p>}
          <div className={spent ? "composer spent" : "composer"}>
            <textarea
              ref={input}
              className="composer-input"
              rows={1}
              value={draft}
              maxLength={2000}
              placeholder={spent && usage ? exhaustedHint(usage) : "Напишіть асистенту"}
              disabled={busy || spent}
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
            <div className="composer-bar">
              {status.actions && (
                <AskPicker
                  value={ask}
                  onChange={(m) => {
                    setAsk(m);
                    saveAsk(m);
                  }}
                />
              )}
              {busy && stopper.current ? (
                <button className="composer-send stop" aria-label="зупинити" title="зупинити" onClick={() => stopper.current?.abort()}>
                  <Icon name="stop" size={14} />
                </button>
              ) : (
                <button className="composer-send" aria-label="надіслати" title="надіслати" disabled={busy || !draft.trim() || spent} onClick={() => void send()}>
                  <Icon name="send" size={18} />
                </button>
              )}
            </div>
          </div>
          {(privacy || status.developer) && (
            <p className="chat-note">
              {privacy && <span>Перш ніж почати: повідомлення обробляють TypeSafe AI та Anthropic у США, тож паролі й особисті дані краще сюди не писати.</span>}
              {status.developer && (
                <a className="chat-note-link" {...linkProps({ page: "reports", id: null })}>
                  звернення
                </a>
              )}
            </p>
          )}
        </div>
      </div>
    </section>
  );
}

const EXAMPLES_ACTIONS = ["Створи набір з неправильних дієслів", "Додай у «Слова» картку cat — кіт", "Перенеси англійські набори в папку «Мови»", "Кнопка «зберегти» нічого не робить"];
const EXAMPLES_REPORT = ["Кнопка «зберегти» нічого не робить", "Не можу видалити набір"];

function useDismiss(open: boolean, close: () => void, root: RefObject<HTMLDivElement | null>) {
  useEffect(() => {
    if (!open) return;
    const away = (e: PointerEvent) => {
      if (root.current && !root.current.contains(e.target as Node)) close();
    };
    const escape = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        e.stopPropagation();
        close();
      }
    };
    const el = root.current;
    document.addEventListener("pointerdown", away);
    el?.addEventListener("keydown", escape);
    return () => {
      document.removeEventListener("pointerdown", away);
      el?.removeEventListener("keydown", escape);
    };
  }, [open]);
}

type SwitchProps = {
  conversations: ChatConversation[];
  current: string | null;
  title: string;
  busy: boolean;
  onOpen: (id: string) => void;
  onCreate: () => void;
};

function ConversationSwitch({ conversations, current, title, busy, onOpen, onCreate }: SwitchProps) {
  const [open, setOpen] = useState(false);
  const root = useRef<HTMLDivElement>(null);
  useDismiss(open, () => setOpen(false), root);

  const choose = (act: () => void) => {
    setOpen(false);
    act();
  };

  return (
    <div className="chat-switch" ref={root}>
      <button className="chat-switch-button" aria-haspopup="menu" aria-expanded={open} title="розмови" disabled={busy} onClick={() => setOpen(!open)}>
        <span>{title}</span>
        <Icon name="chevron" size={14} />
      </button>
      {open && (
        <div className="chat-switch-menu" role="menu" aria-label="розмови">
          <button role="menuitem" className="chat-switch-item new" onClick={() => choose(onCreate)}>
            <Icon name="plus" size={16} />
            <span>нова розмова</span>
          </button>
          {conversations.map((c) => (
            <button key={c.id} role="menuitemradio" aria-checked={c.id === current} className="chat-switch-item" onClick={() => choose(() => onOpen(c.id))}>
              <span>{conversationTitle(c)}</span>
              {c.id === current && <Icon name="check" size={16} />}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}

type ListProps = {
  conversations: ChatConversation[];
  current: string | null;
  busy: boolean;
  onOpen: (id: string) => void;
  onCreate: () => void;
  onRename: (id: string, title: string) => void;
  onRemove: (id: string) => void;
};

function ConversationList({ conversations, current, busy, onOpen, onCreate, onRename, onRemove }: ListProps) {
  return (
    <nav className="chat-list" aria-label="розмови">
      <button className="chat-list-new" disabled={busy} onClick={onCreate}>
        <Icon name="plus" size={16} />
        нова розмова
      </button>
      <ul className="chat-list-items">
        {conversations.map((c) => (
          <ConversationRow
            key={c.id}
            conversation={c}
            current={c.id === current}
            busy={busy}
            onOpen={() => onOpen(c.id)}
            onRename={(title) => onRename(c.id, title)}
            onRemove={() => onRemove(c.id)}
          />
        ))}
      </ul>
    </nav>
  );
}

type RowProps = {
  conversation: ChatConversation;
  current: boolean;
  busy: boolean;
  onOpen: () => void;
  onRename: (title: string) => void;
  onRemove: () => void;
};

function ConversationRow({ conversation, current, busy, onOpen, onRename, onRemove }: RowProps) {
  const [mode, setMode] = useState<"view" | "edit" | "confirm">("view");
  const [draft, setDraft] = useState("");
  const title = conversationTitle(conversation);

  const save = () => {
    const next = draft.trim();
    setMode("view");
    if (next && next !== conversation.title) onRename(next);
  };

  if (mode === "edit") {
    return (
      <li className="chat-conv editing">
        <input
          className="chat-conv-edit"
          value={draft}
          maxLength={80}
          autoFocus
          aria-label="назва розмови"
          onChange={(e) => setDraft(e.target.value)}
          onBlur={save}
          onKeyDown={(e) => {
            if (e.key === "Enter") save();
            if (e.key === "Escape") setMode("view");
          }}
        />
      </li>
    );
  }

  if (mode === "confirm") {
    return (
      <li className={current ? "chat-conv current" : "chat-conv"}>
        <div className="chat-conv-confirm" role="group" aria-label={`видалити «${title}»`}>
          <span>Видалити?</span>
          <button className="ghost small" onClick={() => setMode("view")}>
            ні
          </button>
          <button
            className="primary small danger"
            disabled={busy}
            onClick={() => {
              setMode("view");
              onRemove();
            }}
          >
            так
          </button>
        </div>
      </li>
    );
  }

  return (
    <li className={current ? "chat-conv current" : "chat-conv"}>
      <button className="chat-conv-open" aria-current={current ? "true" : undefined} disabled={busy && !current} title={title} onClick={onOpen}>
        {title}
      </button>
      <span className="chat-conv-tools">
        <button
          className="chat-conv-tool"
          title="перейменувати"
          aria-label={`перейменувати «${title}»`}
          onClick={() => {
            setDraft(conversation.title);
            setMode("edit");
          }}
        >
          <Icon name="compose" size={15} />
        </button>
        <button className="chat-conv-tool danger" title="видалити" aria-label={`видалити «${title}»`} disabled={busy} onClick={() => setMode("confirm")}>
          <Icon name="trash" size={15} />
        </button>
      </span>
    </li>
  );
}

function AskPicker({ value, onChange }: { value: AskMode; onChange: (mode: AskMode) => void }) {
  const [open, setOpen] = useState(false);
  const root = useRef<HTMLDivElement>(null);
  useDismiss(open, () => setOpen(false), root);

  const current = ASK_MODES.find((m) => m.id === value) ?? ASK_MODES[0]!;

  return (
    <div className="ask-picker" ref={root}>
      <button className="ask-button" aria-haspopup="menu" aria-expanded={open} title="як уточнювати прохання" onClick={() => setOpen(!open)}>
        {current.label}
        <Icon name="chevron" size={14} />
      </button>
      {open && (
        <div className="ask-menu" role="menu" aria-label="як уточнювати прохання">
          {ASK_MODES.map((m) => (
            <button
              key={m.id}
              role="menuitemradio"
              aria-checked={m.id === value}
              className="ask-option"
              onClick={() => {
                onChange(m.id);
                setOpen(false);
              }}
            >
              <strong>{m.label}</strong>
              <span>{m.hint}</span>
            </button>
          ))}
        </div>
      )}
    </div>
  );
}

function DeckLink({ deck, onOpen }: { deck: ChatDeckLink; onOpen?: () => void }) {
  const link = linkProps({ page: "deck", deck: deck.id, tab: "cards" });
  return (
    <a
      className="msg-deck"
      href={link.href}
      aria-label={`відкрити «${deck.name}»`}
      onClick={(e) => {
        link.onClick(e);
        onOpen?.();
      }}
    >
      <span className="emblem">
        <Icon name="deck" size={14} />
      </span>
      <span className="msg-deck-name">{deck.name}</span>
      <Icon name="chevron" size={16} />
    </a>
  );
}

function PendingAction({ pending, busy, onDecide }: { pending: ChatPending; busy: boolean; onDecide: (approve: boolean) => void }) {
  const [now, setNow] = useState(() => new Date());

  useEffect(() => {
    const timer = window.setInterval(() => setNow(new Date()), 15_000);
    return () => window.clearInterval(timer);
  }, []);

  if (expired(pending, now)) return <p className="msg-note">час на підтвердження минув</p>;

  return (
    <div className="chat-confirm">
      <p className="chat-confirm-title">{pendingQuestion(pending)}</p>
      {pending.questions && pending.questions.length > 0 && (
        <ul className="chat-confirm-list">
          {pending.questions.slice(0, 10).map((q, i) => (
            <li key={i}>{q}</li>
          ))}
          {pending.questions.length > 10 && <li className="muted">і ще {pending.questions.length - 10}</li>}
        </ul>
      )}
      <div className="chat-confirm-actions">
        <button className="ghost small" disabled={busy} onClick={() => onDecide(false)}>
          скасувати
        </button>
        <button className="primary small danger" disabled={busy} onClick={() => onDecide(true)}>
          видалити
        </button>
      </div>
    </div>
  );
}

export function ChatDock({ api, route, onChanged }: { api: Api; route: Route; onChanged?: () => void }) {
  const { status, usage, spend } = useChatStatus(api);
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
      {open && <ChatPanel api={api} route={route} status={status} usage={usage} onSpend={spend} variant="popover" onClose={() => setOpen(false)} onChanged={onChanged} />}
      <button className="chat-toggle" aria-expanded={open} aria-label={open ? "закрити асистента" : "відкрити асистента"} onClick={() => setOpen(!open)}>
        {open ? (
          <Icon name="close" size={22} />
        ) : (
          <svg viewBox="0 0 24 24" width="22" height="22" aria-hidden="true">
            <path
              d="M4 5.5A2.5 2.5 0 0 1 6.5 3h11A2.5 2.5 0 0 1 20 5.5v8a2.5 2.5 0 0 1-2.5 2.5H10l-4.2 3.6c-.5.4-1.3.1-1.3-.6V16A2.5 2.5 0 0 1 4 13.5z"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.8"
              strokeLinejoin="round"
            />
          </svg>
        )}
      </button>
    </div>
  );
}

export function AssistantPage({ api, route, onChanged }: { api: Api; route: Route; onChanged?: () => void }) {
  const { status, usage, spend } = useChatStatus(api);

  return (
    <section className="stack assistant-page">
      <div className="page-head">
        <h1 className="section-title">Асистент</h1>
        <p>
          {status?.actions === false
            ? "Розкажіть, що не працює, і асистент передасть це розробникам."
            : "Створює набори й картки, розкладає їх по папках і передає розробникам, коли щось не працює."}
        </p>
      </div>
      {status === undefined ? (
        <p className="empty">завантаження…</p>
      ) : status === null ? (
        <p className="empty">Асистент зараз недоступний. Спробуйте пізніше.</p>
      ) : !status.enabled ? (
        <p className="empty">Асистент зараз вимкнений.</p>
      ) : (
        <ChatPanel api={api} route={route} status={status} usage={usage} onSpend={spend} variant="page" onChanged={onChanged} />
      )}
    </section>
  );
}
