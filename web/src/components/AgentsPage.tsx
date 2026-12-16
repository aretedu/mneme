import { useCallback, useEffect, useState } from "react";
import type { AgentScope, AgentToken, Api } from "../lib/api";
import { ConfirmDialog } from "./DeckBrowser";

type Props = {
  api: Api;
};

const dateTime = new Intl.DateTimeFormat("uk", { dateStyle: "medium", timeStyle: "short" });

function when(value: string | null): string {
  return value ? dateTime.format(new Date(value)) : "ще не використовувався";
}

function CopyField({ value, label }: { value: string; label: string }) {
  const [copied, setCopied] = useState(false);
  return (
    <div className="copy-field">
      <code aria-label={label}>{value}</code>
      <button
        className="ghost"
        onClick={() => {
          void navigator.clipboard?.writeText(value).then(() => {
            setCopied(true);
            window.setTimeout(() => setCopied(false), 1500);
          });
        }}
      >
        {copied ? "скопійовано" : "копіювати"}
      </button>
    </div>
  );
}

export function AgentsPage({ api }: Props) {
  const origin = window.location.origin;
  const mcpUrl = `${origin}/mcp`;
  const [tokens, setTokens] = useState<AgentToken[] | null>(null);
  const [name, setName] = useState("");
  const [scope, setScope] = useState<AgentScope>("write");
  const [created, setCreated] = useState<{ secret: string; name: string } | null>(null);
  const [revoking, setRevoking] = useState<AgentToken | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    try {
      setTokens(await api.agentTokens.list());
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  }, [api]);

  useEffect(() => {
    void load();
  }, [load]);

  const create = async () => {
    if (!name.trim() || busy) return;
    setBusy(true);
    setError(null);
    try {
      const result = await api.agentTokens.create(name.trim(), scope);
      setCreated({ secret: result.secret, name: result.token.name });
      setName("");
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };

  const apps = tokens?.filter((t) => t.kind === "oauth") ?? [];
  const personal = tokens?.filter((t) => t.kind === "personal") ?? [];

  return (
    <section className="stack agents-page">
      <div className="page-head">
        <h1 className="section-title">ШІ-агенти</h1>
        <p>Підключіть Claude, ChatGPT, Cursor чи іншого агента до своїх наборів через MCP: він зможе читати, створювати й змінювати картки.</p>
      </div>
      <p className="muted small agents-note">Набори з позначкою «Не змінюється ШІ» агент лише читає.</p>

      <div className="settings-line agents-block">
        <div className="stack">
          <strong>Адреса MCP-сервера</strong>
          <CopyField value={mcpUrl} label="адреса MCP" />
          <ul className="agents-howto muted small">
            <li>
              <strong>Claude</strong> (сайт чи застосунок): Налаштування → Конектори → Додати власний конектор → вставте адресу. Увійдіть і дозвольте доступ.
            </li>
            <li>
              <strong>Claude Code</strong>: <code>claude mcp add --transport http mneme {mcpUrl}</code>
            </li>
            <li>
              <strong>Інші агенти</strong>: якщо клієнт не вміє OAuth, створіть токен нижче й передавайте його в заголовку <code>Authorization: Bearer …</code>.
            </li>
          </ul>
        </div>
      </div>

      <div className="settings-line agents-block">
        <div className="stack">
          <strong>Навичка для будь-якого чату</strong>
          <p className="muted small">
            SKILL.md пояснює ШІ формат набору карток mneme. Додайте навичку в Claude або дайте посилання будь-якому агенту, і він згенерує JSON, який можна імпортувати на сторінці карток.
          </p>
          <div className="row start">
            <a className="primary panel-link" href="/skill/mneme-decks-skill.zip" download>
              завантажити навичку (.zip)
            </a>
            <a className="ghost panel-link" href="/skill/SKILL.md" target="_blank" rel="noopener">
              відкрити SKILL.md
            </a>
          </div>
          <CopyField value={`${origin}/skill/SKILL.md`} label="посилання на SKILL.md" />
        </div>
      </div>

      {apps.length > 0 && (
        <div className="stack">
          <h2 className="subhead">Підключені застосунки</h2>
          <ul className="token-list">
            {apps.map((t) => (
              <TokenRow key={t.id} token={t} onRevoke={() => setRevoking(t)} />
            ))}
          </ul>
        </div>
      )}

      <div className="stack">
        <h2 className="subhead">Персональні токени</h2>
        <div className="token-form">
          <input className="field" placeholder="назва, наприклад «ноутбук, Cursor»" value={name} maxLength={100} onChange={(e) => setName(e.target.value)} onKeyDown={(e) => e.key === "Enter" && void create()} aria-label="назва токена" />
          <select className="field" value={scope} onChange={(e) => setScope(e.target.value as AgentScope)} aria-label="доступ токена">
            <option value="write">читання і зміни</option>
            <option value="read">лише читання</option>
          </select>
          <button className="primary" disabled={!name.trim() || busy} onClick={() => void create()}>
            створити
          </button>
        </div>
        {created && (
          <div className="notice token-secret" role="status">
            <span>
              Токен «{created.name}» показано лише раз. Скопіюйте його зараз і збережіть у налаштуваннях агента.
            </span>
            <CopyField value={created.secret} label="новий токен" />
            <button className="link" onClick={() => setCreated(null)}>
              готово
            </button>
          </div>
        )}
        {error && <p className="form-error">{error}</p>}
        {tokens === null ? (
          <p className="empty">завантаження…</p>
        ) : personal.length === 0 ? (
          <p className="muted small">Токенів ще немає.</p>
        ) : (
          <ul className="token-list">
            {personal.map((t) => (
              <TokenRow key={t.id} token={t} onRevoke={() => setRevoking(t)} />
            ))}
          </ul>
        )}
      </div>

      {revoking && (
        <ConfirmDialog
          title={`Відкликати «${revoking.name}»?`}
          text={revoking.kind === "oauth" ? "Застосунок втратить доступ до карток, доки ви не підключите його знову." : "Агенти з цим токеном одразу втратять доступ."}
          confirm="відкликати"
          onClose={() => setRevoking(null)}
          onConfirm={async () => {
            await api.agentTokens.remove(revoking.id);
            await load();
          }}
        />
      )}
    </section>
  );
}

function TokenRow({ token, onRevoke }: { token: AgentToken; onRevoke: () => void }) {
  return (
    <li className="token-row">
      <div>
        <strong>{token.name}</strong>
        <p className="meta">
          <span>{token.scope === "write" ? "читання і зміни" : "лише читання"}</span>
          <span className="mono">{token.prefix}…</span>
          <span>створено {dateTime.format(new Date(token.createdAt))}</span>
          <span>{token.lastUsedAt ? `востаннє ${when(token.lastUsedAt)}` : when(null)}</span>
        </p>
      </div>
      <button className="ghost danger-text" onClick={onRevoke}>
        відкликати
      </button>
    </li>
  );
}
