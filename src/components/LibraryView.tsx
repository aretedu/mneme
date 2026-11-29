import { useCallback, useEffect, useState } from "react";
import type { Api, DriveFile, DriveSort, DriveUsage } from "../lib/api";
import { fileDate, formatBytes, kindOf, serviceLabel, usageLevel, usageShare } from "../lib/library";

const PAGE = 30;

const SORTS: { value: DriveSort; label: string }[] = [
  { value: "recent", label: "нові" },
  { value: "size", label: "найбільші" },
];

type Props = {
  api: Api;
  onChanged?: () => void;
};

export function LibraryView({ api, onChanged }: Props) {
  const [sort, setSort] = useState<DriveSort>("recent");
  const [usage, setUsage] = useState<DriveUsage | null>(null);
  const [files, setFiles] = useState<DriveFile[]>([]);
  const [more, setMore] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const report = (e: unknown) => setError(e instanceof Error ? e.message : String(e));

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    setError(null);
    Promise.all([api.drive.usage(), api.drive.files(sort, PAGE + 1, 0)])
      .then(([u, page]) => {
        if (cancelled) return;
        setUsage(u);
        setFiles(page.slice(0, PAGE));
        setMore(page.length > PAGE);
      })
      .catch((e) => !cancelled && report(e))
      .finally(() => !cancelled && setLoading(false));
    return () => {
      cancelled = true;
    };
  }, [api, sort]);

  const loadMore = async () => {
    try {
      const page = await api.drive.files(sort, PAGE + 1, files.length);
      setFiles((prev) => [...prev, ...page.slice(0, PAGE)]);
      setMore(page.length > PAGE);
    } catch (e) {
      report(e);
    }
  };

  const remove = useCallback(
    async (file: DriveFile) => {
      const deleted = await api.drive.remove(file.id);
      setFiles((prev) => prev.filter((f) => f.id !== file.id));
      setUsage(deleted.usage);
      onChanged?.();
    },
    [api, onChanged],
  );

  return (
    <section className="stack library">
      <div className="list-head">
        <h2 className="subhead">Файли</h2>
        <div className="choices-inline" role="radiogroup" aria-label="сортування">
          {SORTS.map((s) => (
            <button
              key={s.value}
              role="radio"
              aria-checked={sort === s.value}
              className={sort === s.value ? "link active" : "link"}
              onClick={() => setSort(s.value)}
            >
              {s.label}
            </button>
          ))}
        </div>
      </div>

      {usage && <UsageMeter usage={usage} />}
      {error && <p className="form-error">{error}</p>}

      {loading && files.length === 0 ? (
        <p className="empty">завантаження…</p>
      ) : files.length === 0 ? (
        <div className="empty">
          <p className="empty-title">Файлів ще немає</p>
          <p>Тут з'являться фото карток, озвучка й записи віршів.</p>
        </div>
      ) : (
        <ul className="files">
          {files.map((file) => (
            <FileRow key={file.id} file={file} src={api.drive.contentUrl(file.id)} onRemove={remove} />
          ))}
        </ul>
      )}

      {more && (
        <button className="ghost" onClick={() => void loadMore()}>
          ще
        </button>
      )}
    </section>
  );
}

function UsageMeter({ usage }: { usage: DriveUsage }) {
  const share = usageShare(usage.usedBytes, usage.quotaBytes);
  const level = usageLevel(usage.usedBytes, usage.quotaBytes);
  const percent = Math.round(share * 100);

  return (
    <div className={`usage ${level}`}>
      <div className="usage-numbers">
        <span className="usage-used">{formatBytes(usage.usedBytes)}</span>
        <span className="muted">з {formatBytes(usage.quotaBytes)}</span>
        <span className="muted small usage-files">файлів: {usage.files}</span>
      </div>
      <div
        className="usage-track"
        role="meter"
        aria-label="зайнято місця"
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={percent}
        aria-valuetext={`${formatBytes(usage.usedBytes)} з ${formatBytes(usage.quotaBytes)}`}
      >
        <div className="usage-fill" style={{ width: `${Math.max(share * 100, usage.usedBytes > 0 ? 1 : 0)}%` }} />
      </div>
      {level === "full" ? (
        <p className="form-error">Місце закінчилось: нові фото не збережуться, доки ви не видалите щось непотрібне.</p>
      ) : level === "warn" ? (
        <p className="muted small">Місце майже закінчилось. Відсортуйте за розміром, щоб знайти найбільші файли.</p>
      ) : (
        <p className="muted small">Безкоштовно доступно {formatBytes(usage.quotaBytes)} на людину.</p>
      )}
    </div>
  );
}

type RowProps = {
  file: DriveFile;
  src: string;
  onRemove: (file: DriveFile) => Promise<void>;
};

function FileRow({ file, src, onRemove }: RowProps) {
  const [confirm, setConfirm] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const kind = kindOf(file.contentType);

  const remove = async () => {
    setBusy(true);
    setError(null);
    try {
      await onRemove(file);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      setBusy(false);
    }
  };

  return (
    <li className="file-row">
      {kind === "image" ? (
        <a href={src} target="_blank" rel="noopener" className="file-preview" aria-label={`відкрити ${file.name}`}>
          <img src={src} alt="" loading="lazy" />
        </a>
      ) : (
        <span className="file-preview file-generic">{kind === "audio" ? "аудіо" : "файл"}</span>
      )}
      <div className="file-body">
        <p className="file-name">{file.name}</p>
        <p className="meta">
          <span>{serviceLabel(file.service)}</span>
          <span>{formatBytes(file.size)}</span>
          <span>{fileDate(file.createdAt)}</span>
        </p>
        {kind === "audio" && <audio className="file-audio" controls preload="none" src={src} />}
        {error && <p className="form-error">{error}</p>}
      </div>
      <div className="file-actions">
        {confirm ? (
          <>
            <span className="muted small">{file.service === "cards" ? "фото зникне з картки" : "видалити назавжди?"}</span>
            <button className="link danger" disabled={busy} onClick={() => void remove()}>
              {busy ? "…" : "видалити"}
            </button>
            <button className="link" disabled={busy} onClick={() => setConfirm(false)}>
              ні
            </button>
          </>
        ) : (
          <button className="link" onClick={() => setConfirm(true)}>
            видалити
          </button>
        )}
      </div>
    </li>
  );
}
