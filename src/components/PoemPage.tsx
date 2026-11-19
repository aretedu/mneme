import { useCallback, useEffect, useState } from "react";
import type { Api, Association, Folder, Poem, Recording } from "../lib/api";
import { folderPath } from "../lib/decks";
import { navigate, type PoemTab } from "../lib/route";
import { ConfirmDialog, ItemMenu, MoveDialog } from "./DeckBrowser";
import { LearnView } from "./LearnView";
import { PicturesView } from "./PicturesView";
import { PoemAudio } from "./PoemAudio";
import { PoemBreadcrumbs } from "./PoemBrowser";
import { usePlayer } from "./PoemSpeech";
import { PoemText } from "./PoemText";
import { Segmented } from "./Segmented";

type Props = {
  api: Api;
  poemId: string;
  folders: Folder[];
  tab: PoemTab;
  onChanged: () => Promise<void>;
};

export function PoemPage({ api, poemId, folders, tab, onChanged }: Props) {
  const [poem, setPoem] = useState<Poem | null>(null);
  const [associations, setAssociations] = useState<Association[]>([]);
  const [recordings, setRecordings] = useState<Recording[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [menu, setMenu] = useState(false);
  const [dialog, setDialog] = useState<"move" | "delete" | null>(null);
  const player = usePlayer(api, poem?.voice ?? "", `poems/${poemId}`);

  const report = useCallback((e: unknown) => setError(e instanceof Error ? e.message : String(e)), []);

  const reloadExtras = useCallback(async () => {
    const [a, r] = await Promise.all([api.poetry.associations(poemId), api.poetry.recordings(poemId)]);
    setAssociations(a);
    setRecordings(r);
  }, [api, poemId]);

  useEffect(() => {
    let cancelled = false;
    setError(null);
    Promise.all([api.poetry.poem(poemId), api.poetry.associations(poemId), api.poetry.recordings(poemId)])
      .then(([p, a, r]) => {
        if (cancelled) return;
        setPoem(p);
        setAssociations(a);
        setRecordings(r);
      })
      .catch((e) => !cancelled && report(e));
    return () => {
      cancelled = true;
    };
  }, [api, poemId, report]);

  const save = useCallback(
    async (patch: Partial<Pick<Poem, "text" | "voice">>, autoStress = false) => {
      if (!poem) return;
      const next = await api.poetry.update(poem.id, {
        title: poem.title,
        author: poem.author,
        authorship: poem.authorship,
        language: poem.language,
        source: poem.source,
        text: patch.text ?? poem.text,
        voice: patch.voice ?? poem.voice,
        version: poem.version,
        autoStress,
      });
      setPoem(next);
      if (patch.text !== undefined || autoStress) await reloadExtras();
      await onChanged();
    },
    [api, poem, reloadExtras, onChanged],
  );

  if (error && !poem) {
    return (
      <div className="empty">
        <p>{error}</p>
        <button className="ghost" onClick={() => navigate({ page: "poems", folder: null })}>
          до віршів
        </button>
      </div>
    );
  }
  if (!poem) return <p className="empty">завантаження…</p>;

  const path = folderPath(folders, poem.folderId);

  return (
    <section className="stack poem-page">
      <div className="page-head">
        <PoemBreadcrumbs path={path} poem={poem.title} />
        <div className="page-actions">
          <button className="ghost" onClick={() => navigate({ page: "poem-edit", poem: poem.id })}>
            редагувати
          </button>
          <div className="inline-menu">
            <ItemMenu
              open={menu}
              onToggle={() => setMenu((v) => !v)}
              onClose={() => setMenu(false)}
              items={[
                { label: "перемістити", run: () => setDialog("move") },
                { label: "видалити", danger: true, run: () => setDialog("delete") },
              ]}
            />
          </div>
        </div>
      </div>

      <header className="poem-head">
        <h1 className="section-title">{poem.title}</h1>
        <p className="muted poem-byline">
          {poem.author || (poem.authorship === "own" ? "власний вірш" : "автор не вказаний")}
          {poem.authorship === "own" && poem.author && <span className="poem-own">власний</span>}
          {poem.source && <span className="small"> · {poem.source}</span>}
        </p>
      </header>

      <Segmented
        label="вкладки вірша"
        className="deck-tabs"
        items={[
          { id: "text", label: "текст" },
          { id: "learn", label: "вивчення" },
          { id: "pictures", label: "малюнки" },
          { id: "audio", label: "аудіо" },
        ]}
        active={tab}
        onSelect={(next) => {
          player.stop();
          navigate({ page: "poem", poem: poem.id, tab: next });
        }}
      />

      {error && (
        <div className="notice" role="alert">
          <span>{error}</span>
          <button className="link" onClick={() => setError(null)}>
            закрити
          </button>
        </div>
      )}
      {player.error && <p className="form-error">{player.error}</p>}

      {tab === "text" && <PoemText api={api} poem={poem} associations={associations} player={player} onSave={save} onError={report} />}
      {tab === "learn" && <LearnView api={api} poem={poem} associations={associations} recordings={recordings} player={player} />}
      {tab === "pictures" && <PicturesView api={api} poem={poem} associations={associations} onChanged={reloadExtras} onError={report} />}
      {tab === "audio" && <PoemAudio api={api} poem={poem} recordings={recordings} player={player} onSave={save} onChanged={reloadExtras} onError={report} />}

      {dialog === "move" && (
        <MoveDialog
          folders={folders}
          rootLabel="Вірші (корінь)"
          current={poem.folderId}
          title={`Перемістити «${poem.title}»`}
          onClose={() => setDialog(null)}
          onMove={async (target) => {
            const moved = await api.poetry.move(poem.id, target);
            setPoem({ ...poem, folderId: moved.folderId });
            await onChanged();
          }}
        />
      )}
      {dialog === "delete" && (
        <ConfirmDialog
          title={`Видалити «${poem.title}»?`}
          text="Разом із віршем зникнуть прогрес вивчення, малюнки та ваші записи. Це не можна скасувати."
          confirm="видалити"
          onClose={() => setDialog(null)}
          onConfirm={async () => {
            await api.poetry.remove(poem.id);
            await onChanged();
            navigate({ page: "poems", folder: poem.folderId }, true);
          }}
        />
      )}
    </section>
  );
}
