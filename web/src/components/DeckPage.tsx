import { useEffect, useState } from "react";
import type { Api, Author, Deck, Folder } from "../lib/api";
import { defaultSplitSize, folderPath, MAX_SPLIT_PARTS, splitPlan } from "../lib/decks";
import { navigate, type DeckTab } from "../lib/route";
import { CardsView } from "./CardsView";
import { Breadcrumbs, ConfirmDialog, MoveDialog } from "./DeckBrowser";
import { FilesPanel, SharePanel } from "./DeckTools";
import { DocumentEditor } from "./DocumentEditor";
import { Icon, Modal } from "./Modal";
import { ReviewSettingsPanel } from "./ReviewSettings";
import { ReviewView } from "./ReviewView";
import { Segmented } from "./Segmented";
import { StatsView } from "./StatsView";

type Section = "general" | "review" | "access" | "files" | "json";

const SECTIONS: { id: Section; label: string }[] = [
  { id: "general", label: "загальне" },
  { id: "review", label: "повторення" },
  { id: "access", label: "доступ" },
  { id: "files", label: "імпорт і експорт" },
  { id: "json", label: "json" },
];

type Props = {
  api: Api;
  deck: Deck;
  decks: Deck[];
  folders: Folder[];
  tab: DeckTab;
  originAuthor: Author | null;
  onChanged: () => Promise<void>;
  onDeckChange: (deck: Deck) => void;
  onError: (e: unknown) => void;
};

export function DeckPage({ api, deck, decks, folders, tab, originAuthor, onChanged, onDeckChange, onError }: Props) {
  const [settings, setSettings] = useState<Section | null>(null);
  const [cardsVersion, setCardsVersion] = useState(0);
  const path = folderPath(folders, deck.folderId);

  return (
    <section className="stack deck-page" data-tab={tab}>
      <Breadcrumbs path={path} deck={deck.name} />
      <div className="page-head">
        <div className="page-title deck-title">
          <h1 className="section-title">{deck.name}</h1>
          {deck.description && <p className="muted">{deck.description}</p>}
          {deck.origin && <p className="muted small">на основі набору {originAuthor ? `від ${originAuthor.displayName}` : "іншого автора"}</p>}
        </div>
      </div>

      <div className="deck-nav">
        <Segmented
          label="вкладки набору"
          className="deck-tabs"
          items={[
            { id: "cards", label: "картки" },
            { id: "review", label: "повторення" },
            { id: "stats", label: "статистика" },
          ]}
          active={tab}
          onSelect={(next) => navigate({ page: "deck", deck: deck.id, tab: next })}
        />
        <button className="round-button" onClick={() => setSettings("general")} aria-label="налаштування набору" title="налаштування набору">
          <Icon name="settings" size={18} />
        </button>
      </div>

      {tab === "cards" ? (
        <CardsView key={`${deck.id}:${cardsVersion}`} api={api} deckId={deck.id} decks={decks} onError={onError} />
      ) : tab === "review" ? (
        <ReviewView api={api} deckId={deck.id} onError={onError} onEmpty={() => navigate({ page: "deck", deck: deck.id, tab: "cards" })} />
      ) : (
        <StatsView api={api} deckId={deck.id} deckName={deck.name} onError={onError} />
      )}

      {settings && (
        <DeckSettings
          api={api}
          deck={deck}
          folders={folders}
          section={settings}
          onSection={setSettings}
          onClose={() => setSettings(null)}
          onDeckChange={onDeckChange}
          onChanged={onChanged}
          onCardsChanged={() => setCardsVersion((v) => v + 1)}
        />
      )}
    </section>
  );
}

type SettingsProps = {
  api: Api;
  deck: Deck;
  folders: Folder[];
  section: Section;
  onSection: (s: Section) => void;
  onClose: () => void;
  onDeckChange: (deck: Deck) => void;
  onChanged: () => Promise<void>;
  onCardsChanged: () => void;
};

function DeckSettings({ api, deck, folders, section, onSection, onClose, onDeckChange, onChanged, onCardsChanged }: SettingsProps) {
  return (
    <Modal title={`Налаштування «${deck.name}»`} onClose={onClose} wide>
      <div className="settings">
        <nav className="settings-nav" aria-label="розділи налаштувань">
          {SECTIONS.map((s) => (
            <button key={s.id} className={section === s.id ? "settings-tab active" : "settings-tab"} aria-current={section === s.id ? "page" : undefined} onClick={() => onSection(s.id)}>
              {s.label}
            </button>
          ))}
        </nav>
        <div className="settings-body">
          {section === "general" && <GeneralSettings api={api} deck={deck} folders={folders} onDeckChange={onDeckChange} onChanged={onChanged} onDeleted={onClose} />}
          {section === "review" && <ReviewSettingsPanel api={api} deck={deck} />}
          {section === "access" && <SharePanel api={api} deck={deck} onChange={onDeckChange} />}
          {section === "files" && (
            <FilesPanel
              api={api}
              deck={deck}
              onImported={async (deckId) => {
                await onChanged();
                onCardsChanged();
                if (deckId !== deck.id) {
                  onClose();
                  navigate({ page: "deck", deck: deckId, tab: "cards" });
                }
              }}
            />
          )}
          {section === "json" && (
            <DocumentEditor
              api={api}
              deck={deck}
              embedded
              onClose={onClose}
              onApplied={() => {
                void onChanged();
                onCardsChanged();
              }}
            />
          )}
        </div>
      </div>
    </Modal>
  );
}

function GeneralSettings({ api, deck, folders, onDeckChange, onChanged, onDeleted }: { api: Api; deck: Deck; folders: Folder[]; onDeckChange: (d: Deck) => void; onChanged: () => Promise<void>; onDeleted: () => void }) {
  const [name, setName] = useState(deck.name);
  const [description, setDescription] = useState(deck.description);
  const [busy, setBusy] = useState(false);
  const [saved, setSaved] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [moving, setMoving] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const path = folderPath(folders, deck.folderId);
  const changed = name.trim() !== deck.name || description.trim() !== deck.description;

  const save = async () => {
    setBusy(true);
    setError(null);
    try {
      onDeckChange(await api.decks.update(deck.id, { name: name.trim(), description: description.trim() }));
      setSaved(true);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="stack general-settings">
      <label className="field-label">
        <span className="small muted">назва</span>
        <input className="field" value={name} maxLength={200} onChange={(e) => (setName(e.target.value), setSaved(false))} />
      </label>
      <label className="field-label">
        <span className="small muted">опис</span>
        <textarea className="field" rows={3} value={description} maxLength={5000} onChange={(e) => (setDescription(e.target.value), setSaved(false))} />
      </label>
      {error && <p className="form-error">{error}</p>}
      <div className="row">
        {saved && <span className="hint">збережено</span>}
        <button className="primary" disabled={!changed || !name.trim() || busy} onClick={() => void save()}>
          зберегти
        </button>
      </div>
      <AILockLine api={api} deck={deck} onDeckChange={onDeckChange} />
      <div className="settings-line">
        <div>
          <strong>Папка</strong>
          <p className="muted small">{path.length ? path.map((f) => f.name).join(" / ") : "Картки (корінь)"}</p>
        </div>
        <button className="ghost" onClick={() => setMoving(true)}>
          перемістити
        </button>
      </div>
      <SplitLine api={api} deck={deck} onChanged={onChanged} onDone={onDeleted} />
      <div className="settings-line danger-zone">
        <div>
          <strong>Видалити набір</strong>
          <p className="muted small">Картки, фото й прогрес повторень зникнуть назавжди.</p>
        </div>
        <button className="ghost danger-text" onClick={() => setDeleting(true)}>
          видалити
        </button>
      </div>
      {moving && (
        <MoveDialog
          folders={folders}
          current={deck.folderId}
          title={`Перемістити «${deck.name}»`}
          onClose={() => setMoving(false)}
          onMove={async (target) => {
            onDeckChange(await api.decks.move(deck.id, target));
            await onChanged();
          }}
        />
      )}
      {deleting && (
        <ConfirmDialog
          title={`Видалити «${deck.name}»?`}
          text="Це назавжди видалить набір з усіма картками, фото та прогресом повторень."
          confirm="видалити набір"
          onClose={() => setDeleting(false)}
          onConfirm={async () => {
            await api.decks.remove(deck.id);
            onDeleted();
            await onChanged();
            navigate({ page: "decks", folder: deck.folderId }, true);
          }}
        />
      )}
    </div>
  );
}

function SplitLine({ api, deck, onChanged, onDone }: { api: Api; deck: Deck; onChanged: () => Promise<void>; onDone: () => void }) {
  const [cards, setCards] = useState<number | null>(null);
  const [open, setOpen] = useState(false);

  useEffect(() => {
    let live = true;
    api.cards.list(deck.id).then(
      (list) => live && setCards(list.length),
      () => live && setCards(null),
    );
    return () => {
      live = false;
    };
  }, [api, deck.id]);

  return (
    <div className="settings-line">
      <div>
        <strong>Розділити набір</strong>
        <p className="muted small">Перша частина лишиться тут, решта стануть новими наборами в цій самій папці. Картки переходять разом із прогресом повторень.</p>
      </div>
      <button className="ghost" disabled={cards === null || cards < 2} onClick={() => setOpen(true)}>
        розділити
      </button>
      {open && cards !== null && (
        <SplitDialog
          deck={deck}
          cards={cards}
          onClose={() => setOpen(false)}
          onSplit={async (size) => {
            await api.decks.split(deck.id, size);
            setOpen(false);
            onDone();
            await onChanged();
            navigate({ page: "decks", folder: deck.folderId }, true);
          }}
        />
      )}
    </div>
  );
}

function SplitDialog({ deck, cards, onClose, onSplit }: { deck: Deck; cards: number; onClose: () => void; onSplit: (size: number) => Promise<void> }) {
  const [size, setSize] = useState(defaultSplitSize(cards));
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const plan = splitPlan(cards, size);

  const submit = async () => {
    if (!plan) return;
    setBusy(true);
    setError(null);
    try {
      await onSplit(size);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      setBusy(false);
    }
  };

  return (
    <Modal
      title={`Розділити «${deck.name}»`}
      onClose={onClose}
      footer={
        <>
          <button className="ghost" onClick={onClose}>
            скасувати
          </button>
          <button className="primary" disabled={!plan || busy} onClick={() => void submit()}>
            {busy ? "…" : "розділити"}
          </button>
        </>
      }
    >
      <div className="stack">
        <label className="inline-number">
          <span>карток в одній частині</span>
          <input className="field compact" type="number" min={1} max={cards - 1} value={size} onChange={(e) => setSize(Math.floor(Number(e.target.value)) || 0)} />
        </label>
        <p className="muted small">
          {plan
            ? `Вийде ${plan.parts} ${partWord(plan.parts)} з ${cards} карток: «${deck.name} (1/${plan.parts})» і далі${plan.last !== size ? `, в останньому ${plan.last}` : ""}.`
            : `Від 1 до ${cards - 1} карток в одній частині, не більше ${MAX_SPLIT_PARTS} частин.`}
        </p>
        {error && <p className="form-error">{error}</p>}
      </div>
    </Modal>
  );
}

function partWord(n: number): string {
  const mod10 = n % 10;
  const mod100 = n % 100;
  if (mod10 === 1 && mod100 !== 11) return "набір";
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return "набори";
  return "наборів";
}

function AILockLine({ api, deck, onDeckChange }: { api: Api; deck: Deck; onDeckChange: (d: Deck) => void }) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const toggle = async () => {
    setBusy(true);
    setError(null);
    try {
      onDeckChange(await api.decks.setAILock(deck.id, !deck.aiLocked));
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="settings-line">
      <div>
        <strong>Не змінюється ШІ</strong>
        <p className="muted small">ШІ-агенти через MCP зможуть лише читати набір: без змін і видалення карток. Перемикати це можете тільки ви.</p>
        {error && <p className="form-error">{error}</p>}
      </div>
      <button
        type="button"
        role="switch"
        aria-checked={deck.aiLocked}
        aria-label="Не змінюється ШІ"
        className={deck.aiLocked ? "switch on" : "switch"}
        disabled={busy}
        onClick={() => void toggle()}
      >
        <span className="switch-knob" />
      </button>
    </div>
  );
}
