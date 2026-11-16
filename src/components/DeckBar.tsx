import { useState } from "react";
import type { Api, Author, Deck } from "../lib/api";
import { FilesPanel, SharePanel } from "./DeckTools";

type Props = {
  api: Api;
  originAuthor: Author | null;
  onDeckChange: (deck: Deck) => void;
  onImported: (deckId: string) => void;
  panel: MainPanel;
  onPanel: (panel: MainPanel) => void;
  decks: Deck[];
  selected: string | null;
  onSelect: (id: string) => void;
  onCreate: (name: string) => Promise<void>;
  onRename: (deck: Deck, name: string) => Promise<void>;
  onDelete: (deck: Deck) => Promise<void>;
};

type Mode = "idle" | "create" | "rename" | "confirm" | "share" | "files";

const VISIBILITY_LABEL = { private: "", shared: "за посиланням", public: "публічна" } as const;

export type MainPanel = "json" | "audio" | null;

export function DeckBar({ api, originAuthor, onDeckChange, onImported, panel, onPanel, decks, selected, onSelect, onCreate, onRename, onDelete }: Props) {
  const [mode, setMode] = useState<Mode>("idle");
  const current = decks.find((d) => d.id === selected) ?? null;

  const close = () => setMode("idle");

  return (
    <div className="decks">
      <div className="deck-list" role="tablist" aria-label="колоди">
        {decks.map((deck) => (
          <button
            key={deck.id}
            role="tab"
            aria-selected={deck.id === selected}
            className={deck.id === selected ? "chip active" : "chip"}
            onClick={() => {
              onSelect(deck.id);
              close();
            }}
          >
            {deck.name}
            {deck.visibility !== "private" && <span className="chip-tag">{VISIBILITY_LABEL[deck.visibility]}</span>}
          </button>
        ))}
        {mode === "create" ? (
          <NameForm placeholder="назва колоди" submitLabel="створити" onSubmit={onCreate} onDone={close} />
        ) : (
          <button className="chip add" onClick={() => setMode("create")}>
            + колода
          </button>
        )}
      </div>

      {current && mode === "rename" && (
        <NameForm
          key={current.id}
          initial={current.name}
          placeholder="назва колоди"
          submitLabel="зберегти"
          onSubmit={(name) => onRename(current, name)}
          onDone={close}
        />
      )}

      {current && mode !== "create" && mode !== "rename" && (
        <div className="deck-actions">
          {mode === "confirm" ? (
            <>
              <span className="muted small">видалити «{current.name}» разом з картками?</span>
              <button
                className="link danger"
                onClick={() => {
                  close();
                  void onDelete(current);
                }}
              >
                так
              </button>
              <button className="link" onClick={close}>
                ні
              </button>
            </>
          ) : (
            <>
              <button className="link" onClick={() => setMode("rename")}>
                перейменувати
              </button>
              <button className="link" onClick={() => setMode("confirm")}>
                видалити
              </button>
              <button className={mode === "share" ? "link active" : "link"} onClick={() => setMode(mode === "share" ? "idle" : "share")}>
                доступ
              </button>
              <button className={mode === "files" ? "link active" : "link"} onClick={() => setMode(mode === "files" ? "idle" : "files")}>
                файли
              </button>
              <button className={panel === "audio" ? "link active" : "link"} onClick={() => onPanel(panel === "audio" ? null : "audio")}>
                аудіо
              </button>
              <button className={panel === "json" ? "link active" : "link"} onClick={() => onPanel(panel === "json" ? null : "json")}>
                json
              </button>
            </>
          )}
        </div>
      )}

      {current?.origin && (
        <p className="muted small credit">
          на основі колоди {originAuthor ? `від ${originAuthor.displayName}` : "іншого автора"}
        </p>
      )}

      {current && mode === "share" && <SharePanel key={current.id} api={api} deck={current} onChange={onDeckChange} />}
      {current && mode === "files" && (
        <FilesPanel key={current.id} api={api} deck={current} onImported={(deckId) => onImported(deckId)} />
      )}
    </div>
  );
}

type NameFormProps = {
  initial?: string;
  placeholder: string;
  submitLabel: string;
  onSubmit: (name: string) => Promise<void>;
  onDone: () => void;
};

function NameForm({ initial = "", placeholder, submitLabel, onSubmit, onDone }: NameFormProps) {
  const [name, setName] = useState(initial);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const canSubmit = name.trim() !== "" && !busy;

  return (
    <form
      className="name-form"
      onSubmit={async (e) => {
        e.preventDefault();
        if (!canSubmit) return;
        setBusy(true);
        setError(null);
        try {
          await onSubmit(name.trim());
          onDone();
        } catch (err) {
          setError(err instanceof Error ? err.message : String(err));
          setBusy(false);
        }
      }}
    >
      <input
        className="field compact"
        placeholder={placeholder}
        value={name}
        onChange={(e) => setName(e.target.value)}
        onKeyDown={(e) => e.key === "Escape" && onDone()}
        maxLength={200}
        autoFocus
      />
      <button type="submit" className="link" disabled={!canSubmit}>
        {busy ? "…" : submitLabel}
      </button>
      <button type="button" className="link" onClick={onDone}>
        скасувати
      </button>
      {error && <span className="form-error">{error}</span>}
    </form>
  );
}
