import { useState } from "react";
import type { Api, Folder, LearningOverview, PoemSummary } from "../lib/api";
import { childFolders, descendants, folderPath } from "../lib/decks";
import { lineWord, poemWord } from "../lib/poetry";
import { linkProps, navigate } from "../lib/route";
import { ConfirmDialog, ItemMenu, MoveDialog, NameDialog } from "./DeckBrowser";
import { Icon } from "./Modal";

type Props = {
  api: Api;
  folders: Folder[];
  poems: PoemSummary[];
  progress: Record<string, LearningOverview>;
  folderId: string | null;
  onChanged: () => Promise<void>;
};

type Dialog =
  | { kind: "new-folder" }
  | { kind: "rename-folder"; folder: Folder }
  | { kind: "move"; item: { type: "folder"; folder: Folder } | { type: "poem"; poem: PoemSummary } }
  | { kind: "delete-folder"; folder: Folder }
  | null;

const byTitle = (a: PoemSummary, b: PoemSummary) => a.title.localeCompare(b.title, "uk");

export function PoemBrowser({ api, folders, poems, progress, folderId, onChanged }: Props) {
  const [dialog, setDialog] = useState<Dialog>(null);
  const [menu, setMenu] = useState<string | null>(null);
  const path = folderPath(folders, folderId);
  const current = path[path.length - 1] ?? null;
  const subfolders = childFolders(folders, folderId);
  const here = poems.filter((p) => (p.folderId ?? null) === folderId).sort(byTitle);
  const due = Object.values(progress).reduce((sum, p) => sum + p.due, 0);

  return (
    <section className="stack browser">
      <div className="page-head">
        <PoemBreadcrumbs path={path} />
        <div className="page-actions">
          <button className="ghost" onClick={() => setDialog({ kind: "new-folder" })}>
            <Icon name="folder" size={16} /> папка
          </button>
          <button className="primary" onClick={() => navigate({ page: "poem-new", folder: folderId })}>
            <Icon name="plus" size={16} /> вірш
          </button>
        </div>
      </div>

      {!current && due > 0 && (
        <p className="poem-due muted">
          сьогодні до повторення строф: <strong>{due}</strong>
        </p>
      )}

      {current && (
        <a className="link back-link" {...linkProps({ page: "poems", folder: current.parentId })}>
          <Icon name="back" size={14} /> назад
        </a>
      )}

      {subfolders.length === 0 && here.length === 0 ? (
        <div className="empty">
          <p>{current ? "Папка порожня." : "Тут будуть вірші, які ви вчите напам'ять. Додайте перший."}</p>
        </div>
      ) : (
        <ul className="browser-grid">
          {subfolders.map((f) => {
            const inside = countPoems(folders, poems, f.id);
            return (
              <li key={f.id} className="browser-item folder-item">
                <a className="browser-link" {...linkProps({ page: "poems", folder: f.id })}>
                  <span className="browser-icon">
                    <Icon name="folder" size={28} />
                  </span>
                  <span className="browser-name">{f.name}</span>
                  <span className="muted small">
                    {inside} {poemWord(inside)}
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
          {here.map((p) => {
            const stats = progress[p.id];
            return (
              <li key={p.id} className="browser-item poem-item">
                <a className="browser-link" {...linkProps({ page: "poem", poem: p.id, tab: "text" })}>
                  <span className="browser-icon">
                    <Icon name="poem" size={28} />
                  </span>
                  <span className="browser-name">{p.title}</span>
                  <span className="muted small poem-meta">
                    {p.author || (p.authorship === "own" ? "власний" : "")}
                    {p.author || p.authorship === "own" ? " · " : ""}
                    {p.lines} {lineWord(p.lines)}
                  </span>
                  {stats && (
                    <span className="poem-progress" aria-label={`вивчено строф: ${stats.learned} з ${p.stanzas}`}>
                      <span className="poem-progress-fill" style={{ width: `${Math.min(100, (stats.learned / Math.max(1, p.stanzas)) * 100)}%` }} />
                    </span>
                  )}
                  {stats && stats.due > 0 && <span className="poem-due-badge">повторити: {stats.due}</span>}
                </a>
                <ItemMenu
                  open={menu === p.id}
                  onToggle={() => setMenu(menu === p.id ? null : p.id)}
                  items={[
                    { label: "вчити", run: () => navigate({ page: "poem", poem: p.id, tab: "learn" }) },
                    { label: "редагувати", run: () => navigate({ page: "poem-edit", poem: p.id }) },
                    { label: "перемістити", run: () => setDialog({ kind: "move", item: { type: "poem", poem: p } }) },
                  ]}
                  onClose={() => setMenu(null)}
                />
              </li>
            );
          })}
        </ul>
      )}

      {dialog?.kind === "new-folder" && (
        <NameDialog
          title="Нова папка"
          label="назва папки"
          submit="створити"
          onClose={() => setDialog(null)}
          onSubmit={async (name) => {
            await api.poetry.createFolder(name, folderId);
            await onChanged();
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
            await api.poetry.updateFolder(dialog.folder.id, name, dialog.folder.parentId);
            await onChanged();
          }}
        />
      )}
      {dialog?.kind === "move" && (
        <MoveDialog
          folders={folders}
          rootLabel="Вірші (корінь)"
          exclude={dialog.item.type === "folder" ? dialog.item.folder.id : undefined}
          current={dialog.item.type === "folder" ? dialog.item.folder.parentId : dialog.item.poem.folderId}
          title={`Перемістити «${dialog.item.type === "folder" ? dialog.item.folder.name : dialog.item.poem.title}»`}
          onClose={() => setDialog(null)}
          onMove={async (target) => {
            if (dialog.item.type === "folder") await api.poetry.updateFolder(dialog.item.folder.id, dialog.item.folder.name, target);
            else await api.poetry.move(dialog.item.poem.id, target);
            await onChanged();
          }}
        />
      )}
      {dialog?.kind === "delete-folder" && (
        <ConfirmDialog
          title={`Видалити папку «${dialog.folder.name}»?`}
          text="Видалити можна лише порожню папку. Вірші не видаляються разом із папкою."
          confirm="видалити"
          onClose={() => setDialog(null)}
          onConfirm={async () => {
            await api.poetry.removeFolder(dialog.folder.id);
            await onChanged();
          }}
        />
      )}
    </section>
  );
}

export function PoemBreadcrumbs({ path, poem }: { path: Folder[]; poem?: string }) {
  return (
    <nav className="breadcrumbs" aria-label="шлях">
      <a {...linkProps({ page: "poems", folder: null })}>Вірші</a>
      {path.map((f, i) => (
        <span key={f.id} className="crumb">
          <Icon name="chevron" size={14} />
          {i === path.length - 1 && !poem ? <span aria-current="page">{f.name}</span> : <a {...linkProps({ page: "poems", folder: f.id })}>{f.name}</a>}
        </span>
      ))}
      {poem && (
        <span className="crumb">
          <Icon name="chevron" size={14} />
          <span aria-current="page">{poem}</span>
        </span>
      )}
    </nav>
  );
}

function countPoems(folders: Folder[], poems: PoemSummary[], id: string): number {
  const inside = descendants(folders, id);
  return poems.filter((p) => p.folderId && inside.has(p.folderId)).length;
}
