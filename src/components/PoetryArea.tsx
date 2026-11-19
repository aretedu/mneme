import { useCallback, useEffect, useState } from "react";
import type { Api, Folder, LearningOverview, PoemSummary } from "../lib/api";
import type { Route } from "../lib/route";
import { PoemBrowser } from "./PoemBrowser";
import { PoemEditor } from "./PoemEditor";
import { PoemPage } from "./PoemPage";

type PoetryRoute = Extract<Route, { page: "poems" | "poem" | "poem-new" | "poem-edit" }>;

export function PoetryArea({ api, route }: { api: Api; route: PoetryRoute }) {
  const [poems, setPoems] = useState<PoemSummary[]>([]);
  const [folders, setFolders] = useState<Folder[]>([]);
  const [progress, setProgress] = useState<Record<string, LearningOverview>>({});
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const reload = useCallback(async () => {
    setError(null);
    try {
      const [p, f, o] = await Promise.all([api.poetry.poems(), api.poetry.folders(), api.poetry.overview()]);
      setPoems(p);
      setFolders(f);
      setProgress(Object.fromEntries(o.map((x) => [x.poemId, x])));
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setLoading(false);
    }
  }, [api]);

  useEffect(() => {
    void reload();
  }, [reload]);

  if (loading) return <p className="empty">завантаження…</p>;

  return (
    <>
      {error && (
        <div className="notice" role="alert">
          <span>{error}</span>
          <button className="link" onClick={() => void reload()}>
            ще раз
          </button>
        </div>
      )}
      {route.page === "poems" ? (
        <PoemBrowser
          api={api}
          folders={folders}
          poems={poems}
          progress={progress}
          folderId={route.folder && folders.some((f) => f.id === route.folder) ? route.folder : null}
          onChanged={reload}
        />
      ) : route.page === "poem" ? (
        <PoemPage key={route.poem} api={api} poemId={route.poem} folders={folders} tab={route.tab} onChanged={reload} />
      ) : route.page === "poem-new" ? (
        <PoemEditor api={api} folders={folders} folderId={route.folder && folders.some((f) => f.id === route.folder) ? route.folder : null} poemId={null} onSaved={reload} />
      ) : (
        <PoemEditor key={route.poem} api={api} folders={folders} folderId={null} poemId={route.poem} onSaved={reload} />
      )}
    </>
  );
}
