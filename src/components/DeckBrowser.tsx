import { useState, type DragEvent } from "react";
import type { Api, Deck, Folder } from "../lib/api";
import { canDrop, childFolders, countInside, folderDecks, folderPath, folderTree, type DragItem } from "../lib/decks";
import { linkProps, navigate } from "../lib/route";
import { ImportDialog } from "./ImportDialog";
import { Icon, Modal } from "./Modal";

type Props = {
  api: Api;
  folders: Folder[];
  decks: Deck[];
  folderId: string | null;
  onChanged: () => Promise<void>;
};

type Dialog =
  | { kind: "new-folder" }
  | { kind: "new-deck" }
  | { kind: "import" }
  | { kind: "rename-folder"; folder: Folder }
  | { kind: "move"; item: { type: "folder"; folder: Folder } | { type: "deck"; deck: Deck } }
  | { kind: "delete-folder"; folder: Folder }
  | null;

export function DeckBrowser({ api, folders, decks, folderId, onChanged }: Props) {
  const [dialog, setDialog] = useState<Dialog>(null);
  const [menu, setMenu] = useState<string | null>(null);
  const path = folderPath(folders, folderId);
  const current = path[path.length - 1] ?? null;
  const subfolders = childFolders(folders, folderId);
  const here = folderDecks(decks, folderId);
  const [dragging, setDragging] = useState<DragItem | null>(null);
  const [over, setOver] = useState<string | null>(null);
  const [moveError, setMoveError] = useState<string | null>(null);

  const drop = async (target: string | null) => {
    const item = dragging;
    setDragging(null);
    setOver(null);
    if (!item || !canDrop(folders, decks, item, target)) return;
    setMoveError(null);
    try {
      if (item.type === "folder") {
        const folder = folders.find((f) => f.id === item.id)!;
        await api.folders.update(folder.id, folder.name, target);
      } else {
        await api.decks.move(item.id, target);
      }
      await onChanged();
    } catch (e) {
      setMoveError(e instanceof Error ? e.message : String(e));
    }
  };

  const dropTarget = (target: string | null) => {
    const key = target ?? "root";
    return {
      onDragOver: (e: DragEvent) => {
        if (!dragging || !canDrop(folders, decks, dragging, target)) return;
        e.preventDefault();
        e.dataTransfer.dropEffect = "move";
        if (over !== key) setOver(key);
      },
      onDragLeave: (e: DragEvent) => {
        if (!e.currentTarget.contains(e.relatedTarget as Node) && over === key) setOver(null);
      },
      onDrop: (e: DragEvent) => {
        e.preventDefault();
        void drop(target);
      },
      "data-drop": over === key ? "over" : dragging && canDrop(folders, decks, dragging, target) ? "ready" : undefined,
    };
  };

  const dragSource = (item: DragItem) => ({
    draggable: true,
    onDragStart: (e: DragEvent) => {
      e.dataTransfer.effectAllowed = "move";
      e.dataTransfer.setData("text/plain", item.id);
      setMenu(null);
      setDragging(item);
    },
    onDragEnd: () => {
      setDragging(null);
      setOver(null);
    },
    "data-dragging": dragging?.id === item.id ? "" : undefined,
  });

  return (
    <section className="stack browser">
      {(current || dragging) && <Breadcrumbs path={path} dropTarget={dropTarget} />}
      {moveError && (
        <p className="form-error" role="alert">
          {moveError}
        </p>
      )}
      <div className="page-head">
        <div className="page-title">
          <h1 className="section-title">{current ? current.name : "Картки"}</h1>
          <p className="muted small">
            {[subfolders.length > 0 && `${subfolders.length} ${folderWord(subfolders.length)}`, (here.length > 0 || subfolders.length === 0) && `${here.length} ${deckWord(here.length)}`].filter(Boolean).join(" · ")}
          </p>
        </div>
        <div className="page-actions">
          <button className="ghost" onClick={() => setDialog({ kind: "new-folder" })}>
            <Icon name="folder" size={16} /> папка
          </button>
          <button className="ghost" onClick={() => setDialog({ kind: "import" })}>
            <Icon name="plus" size={16} /> імпорт
          </button>
          <button className="primary" onClick={() => setDialog({ kind: "new-deck" })}>
            <Icon name="plus" size={16} /> набір
          </button>
        </div>
      </div>

      {subfolders.length === 0 && here.length === 0 ? (
        <div className="empty">
          <span className="empty-icon">
            <Icon name="deck" size={26} />
          </span>
          <p className="empty-title">{current ? "Папка порожня" : "Ще немає наборів"}</p>
          <p>{current ? "Додайте сюди набір або вкладену папку." : "Створіть перший набір або імпортуйте готовий з JSON."}</p>
          <button className="primary" onClick={() => setDialog({ kind: "new-deck" })}>
            <Icon name="plus" size={16} /> набір
          </button>
        </div>
      ) : (
        <ul className="browser-grid">
          {subfolders.map((f) => {
            const inside = countInside(folders, decks, f.id);
            return (
              <li key={f.id} className="browser-item folder-item" {...dragSource({ type: "folder", id: f.id })} {...dropTarget(f.id)}>
                <a className="browser-link" {...linkProps({ page: "decks", folder: f.id })}>
                  <span className="browser-icon">
                    <Icon name="folder" size={28} />
                  </span>
                  <span className="browser-name">{f.name}</span>
                  <span className="muted small">
                    {inside.decks} {deckWord(inside.decks)}
                    {inside.folders > 0 && ` · папок: ${inside.folders}`}
                  </span>
                </a>
                <ItemMenu
                  open={menu === f.id}
                  onToggle={() => setMenu(menu === f.id ? null : f.id)}
                  items={[
                    { label: "перейменувати", run: () => setDialog({ kind: "rename-folder", folder: f }) },
                    { label: "перемістити", run: () => setDialog({ kind: "move", item: { type: "folder", folder: f } }) },
                    { label: "видалити", danger: true, run: () => setDialog({ kind: "delete-folder", folder: f }) },
                  ]}
                  onClose={() => setMenu(null)}
                />
              </li>
            );
          })}
          {here.map((d) => (
            <li key={d.id} className="browser-item deck-item" {...dragSource({ type: "deck", id: d.id })}>
              <a className="browser-link" {...linkProps({ page: "deck", deck: d.id, tab: "cards" })}>
                <span className="browser-icon">
                  <Icon name="deck" size={28} />
                </span>
                <span className="browser-name">
                  {d.name}
                  {d.aiLocked && (
                    <span className="ai-lock-badge" title="ШІ не може змінювати цей набір">
                      без ШІ
                    </span>
                  )}
                </span>
                <span className="muted small">{d.visibility === "public" ? "публічний" : d.visibility === "shared" ? "за посиланням" : d.description || "набір"}</span>
              </a>
              <ItemMenu
                open={menu === d.id}
                onToggle={() => setMenu(menu === d.id ? null : d.id)}
                items={[
                  { label: "відкрити", run: () => navigate({ page: "deck", deck: d.id, tab: "cards" }) },
                  { label: "повторювати", run: () => navigate({ page: "deck", deck: d.id, tab: "review" }) },
                  { label: "перемістити", run: () => setDialog({ kind: "move", item: { type: "deck", deck: d } }) },
                ]}
                onClose={() => setMenu(null)}
              />
            </li>
          ))}
        </ul>
      )}

      {dialog?.kind === "new-folder" && (
        <NameDialog
          title="Нова папка"
          label="назва папки"
          submit="створити"
          onClose={() => setDialog(null)}
          onSubmit={async (name) => {
            await api.folders.create(name, folderId);
            await onChanged();
          }}
        />
      )}
      {dialog?.kind === "new-deck" && (
        <NameDialog
          title="Новий набір"
          label="назва набору"
          submit="створити"
          onClose={() => setDialog(null)}
          onSubmit={async (name) => {
            const deck = await api.decks.create({ name, description: "" });
            if (folderId) await api.decks.move(deck.id, folderId);
            await onChanged();
            navigate({ page: "deck", deck: deck.id, tab: "cards" });
          }}
        />
      )}
      {dialog?.kind === "import" && (
        <ImportDialog
          api={api}
          target={{ kind: "new", folderId }}
          onClose={() => setDialog(null)}
          onImported={async (result) => {
            await onChanged();
            navigate({ page: "deck", deck: result.deckId, tab: "cards" });
          }}
        />
      )}
      {dialog?.kind === "rename-folder" && (
        <NameDialog
          title="Перейменувати папку"
          label="назва папки"
          initial={dialog.folder.name}
          submit="зберегти"
          onClose={() => setDialog(null)}
          onSubmit={async (name) => {
            await api.folders.update(dialog.folder.id, name, dialog.folder.parentId);
            await onChanged();
          }}
        />
      )}
      {dialog?.kind === "move" && (
        <MoveDialog
          folders={folders}
          exclude={dialog.item.type === "folder" ? dialog.item.folder.id : undefined}
          current={dialog.item.type === "folder" ? dialog.item.folder.parentId : dialog.item.deck.folderId}
          title={`Перемістити «${dialog.item.type === "folder" ? dialog.item.folder.name : dialog.item.deck.name}»`}
          onClose={() => setDialog(null)}
          onMove={async (target) => {
            if (dialog.item.type === "folder") await api.folders.update(dialog.item.folder.id, dialog.item.folder.name, target);
            else await api.decks.move(dialog.item.deck.id, target);
            await onChanged();
          }}
        />
      )}
      {dialog?.kind === "delete-folder" && (
        <ConfirmDialog
          title={`Видалити папку «${dialog.folder.name}»?`}
          text="Видалити можна лише порожню папку. Набори не видаляються разом із папкою."
          confirm="видалити"
          onClose={() => setDialog(null)}
          onConfirm={async () => {
            await api.folders.remove(dialog.folder.id);
            await onChanged();
          }}
        />
      )}
    </section>
  );
}

type DropProps = Record<string, unknown>;

export function Breadcrumbs({ path, deck, dropTarget }: { path: Folder[]; deck?: string; dropTarget?: (target: string | null) => DropProps }) {
  const drop = (target: string | null) => (dropTarget ? dropTarget(target) : {});
  return (
    <nav className="breadcrumbs" aria-label="шлях">
      <a {...linkProps({ page: "decks", folder: null })} {...drop(null)}>
        Картки
      </a>
      {path.map((f, i) => (
        <span key={f.id} className="crumb">
          <Icon name="chevron" size={14} />
          {i === path.length - 1 && !deck ? (
            <span aria-current="page">{f.name}</span>
          ) : (
            <a {...linkProps({ page: "decks", folder: f.id })} {...drop(f.id)}>
              {f.name}
            </a>
          )}
        </span>
      ))}
      {deck && (
        <span className="crumb">
          <Icon name="chevron" size={14} />
          <span aria-current="page">{deck}</span>
        </span>
      )}
    </nav>
  );
}

type MenuItem = { label: string; run: () => void; danger?: boolean };

export function ItemMenu({ open, onToggle, items, onClose }: { open: boolean; onToggle: () => void; items: MenuItem[]; onClose: () => void }) {
  return (
    <div className="item-menu" onBlur={(e) => !e.currentTarget.contains(e.relatedTarget as Node) && onClose()}>
      <button className="icon-button menu-button" aria-haspopup="menu" aria-expanded={open} aria-label="дії" onClick={onToggle}>
        <Icon name="more" size={18} />
      </button>
      {open && (
        <div className="menu" role="menu">
          {items.map((item) => (
            <button
              key={item.label}
              role="menuitem"
              className={item.danger ? "menu-item danger" : "menu-item"}
              onClick={() => {
                onClose();
                item.run();
              }}
            >
              {item.label}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}

export function NameDialog({ title, label, initial = "", submit, onClose, onSubmit }: { title: string; label: string; initial?: string; submit: string; onClose: () => void; onSubmit: (name: string) => Promise<void> }) {
  const [name, setName] = useState(initial);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const run = async () => {
    if (!name.trim() || busy) return;
    setBusy(true);
    setError(null);
    try {
      await onSubmit(name.trim());
      onClose();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      setBusy(false);
    }
  };
  return (
    <Modal
      title={title}
      onClose={onClose}
      footer={
        <>
          <button className="ghost" onClick={onClose}>
            скасувати
          </button>
          <button className="primary" disabled={!name.trim() || busy} onClick={() => void run()}>
            {busy ? "…" : submit}
          </button>
        </>
      }
    >
      <label className="field-label">
        <span className="small muted">{label}</span>
        <input className="field" value={name} maxLength={200} autoFocus onChange={(e) => setName(e.target.value)} onKeyDown={(e) => e.key === "Enter" && void run()} />
      </label>
      {error && <p className="form-error">{error}</p>}
    </Modal>
  );
}

export function MoveDialog({ folders, exclude, current, title, rootLabel = "Картки (корінь)", onClose, onMove }: { folders: Folder[]; exclude?: string; current: string | null; title: string; rootLabel?: string; onClose: () => void; onMove: (target: string | null) => Promise<void> }) {
  const [target, setTarget] = useState<string | null>(current);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const rows = folderTree(folders, exclude);
  const run = async () => {
    setBusy(true);
    setError(null);
    try {
      await onMove(target);
      onClose();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      setBusy(false);
    }
  };
  return (
    <Modal
      title={title}
      onClose={onClose}
      footer={
        <>
          <button className="ghost" onClick={onClose}>
            скасувати
          </button>
          <button className="primary" disabled={busy || target === current} onClick={() => void run()}>
            {busy ? "…" : "перемістити"}
          </button>
        </>
      }
    >
      <ul className="tree" role="listbox" aria-label="куди перемістити">
        <li>
          <button role="option" aria-selected={target === null} className={target === null ? "tree-row active" : "tree-row"} onClick={() => setTarget(null)}>
            <Icon name="folder" size={16} /> {rootLabel}
          </button>
        </li>
        {rows.map(({ folder, depth }) => (
          <li key={folder.id}>
            <button
              role="option"
              aria-selected={target === folder.id}
              className={target === folder.id ? "tree-row active" : "tree-row"}
              style={{ paddingLeft: 12 + (depth + 1) * 18 }}
              onClick={() => setTarget(folder.id)}
            >
              <Icon name="folder" size={16} /> {folder.name}
            </button>
          </li>
        ))}
      </ul>
      {error && <p className="form-error">{error}</p>}
    </Modal>
  );
}

export function ConfirmDialog({ title, text, confirm, onClose, onConfirm }: { title: string; text: string; confirm: string; onClose: () => void; onConfirm: () => Promise<void> }) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  return (
    <Modal
      title={title}
      onClose={onClose}
      footer={
        <>
          <button className="ghost" onClick={onClose}>
            скасувати
          </button>
          <button
            className="primary danger"
            disabled={busy}
            onClick={async () => {
              setBusy(true);
              setError(null);
              try {
                await onConfirm();
                onClose();
              } catch (e) {
                setError(e instanceof Error ? e.message : String(e));
                setBusy(false);
              }
            }}
          >
            {busy ? "…" : confirm}
          </button>
        </>
      }
    >
      <p className="muted">{text}</p>
      {error && <p className="form-error">{error}</p>}
    </Modal>
  );
}

function folderWord(n: number): string {
  const mod10 = n % 10;
  const mod100 = n % 100;
  if (mod10 === 1 && mod100 !== 11) return "папка";
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return "папки";
  return "папок";
}

function deckWord(n: number): string {
  const mod10 = n % 10;
  const mod100 = n % 100;
  if (mod10 === 1 && mod100 !== 11) return "набір";
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return "набори";
  return "наборів";
}
