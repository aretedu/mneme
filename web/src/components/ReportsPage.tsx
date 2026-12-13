import { useCallback, useEffect, useState } from "react";
import { ApiError, type Api, type Report, type ReportStatus } from "../lib/api";
import { navigate } from "../lib/route";
import { severityLabel, sortReports } from "../lib/reports";

const STATUSES: { id: ReportStatus | ""; label: string }[] = [
  { id: "new", label: "нові" },
  { id: "seen", label: "переглянуті" },
  { id: "fixed", label: "виправлені" },
  { id: "wontfix", label: "не виправлятимемо" },
  { id: "", label: "усі" },
];

const KINDS: Record<Report["kind"], string> = {
  ui_bug: "збій інтерфейсу",
  edge_case: "рідкісний випадок",
  failed_task: "асистент не впорався",
  feedback: "побажання",
};

const STATUS_LABELS: Record<ReportStatus, string> = { new: "нове", seen: "переглянуте", fixed: "виправлене", wontfix: "не виправлятимемо" };

export function ReportsPage({ api, selected }: { api: Api; selected: string | null }) {
  const [filter, setFilter] = useState<ReportStatus | "">(selected ? "" : "new");
  const [reports, setReports] = useState<Report[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [hidden, setHidden] = useState(false);
  const [order, setOrder] = useState<"new" | "severe">("new");

  const load = useCallback(async () => {
    setError(null);
    try {
      setReports(await api.reports.list(filter));
    } catch (e) {
      if (e instanceof ApiError && e.status === 404) setHidden(true);
      else setError(e instanceof Error ? e.message : String(e));
    }
  }, [api, filter]);

  useEffect(() => {
    void load();
  }, [load]);

  useEffect(() => {
    if (selected && reports) document.getElementById(`report-${selected}`)?.scrollIntoView({ block: "center" });
  }, [selected, reports]);

  const setStatus = async (report: Report, status: ReportStatus) => {
    try {
      await api.reports.setStatus(report.id, status);
      setReports((list) => (list ?? []).map((r) => (r.id === report.id ? { ...r, status } : r)).filter((r) => !filter || r.status === filter || r.id === selected));
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  };

  if (hidden) return <p className="empty">Цей розділ доступний лише розробникам.</p>;

  return (
    <section className="stack reports-page">
      <div className="page-head">
        <h1 className="section-title">Звернення</h1>
        <div className="choices reports-filter" role="radiogroup" aria-label="стан звернень">
          {STATUSES.map((s) => (
            <button key={s.id || "all"} role="radio" aria-checked={filter === s.id} className={filter === s.id ? "chip active" : "chip"} onClick={() => setFilter(s.id)}>
              {s.label}
            </button>
          ))}
        </div>
        <div className="choices reports-filter" role="radiogroup" aria-label="порядок звернень">
          {(["new", "severe"] as const).map((o) => (
            <button key={o} role="radio" aria-checked={order === o} className={order === o ? "chip active" : "chip"} onClick={() => setOrder(o)}>
              {o === "new" ? "спершу нові" : "спершу важкі"}
            </button>
          ))}
        </div>
      </div>
      {error && <p className="form-error">{error}</p>}
      {reports === null ? (
        <p className="empty">завантаження…</p>
      ) : reports.length === 0 ? (
        <p className="empty">Тут порожньо.</p>
      ) : (
        <ul className="reports">
          {sortReports(reports, order).map((r) => (
            <li key={r.id} id={`report-${r.id}`} className={r.id === selected ? "panel report selected" : "panel report"}>
              <div className="report-head">
                <span className="badge">{KINDS[r.kind]}</span>
                {severityLabel(r.context.severity) && <span className="badge quiet">{severityLabel(r.context.severity)}</span>}
                {r.context.duplicateOf && (
                  <button className="link small" onClick={() => navigate({ page: "reports", id: r.context.duplicateOf ?? null })}>
                    повтор іншого звернення
                  </button>
                )}
                {r.context.uncertain && <span className="badge quiet">класифікація невпевнена</span>}
                <span className="muted small">{new Date(r.createdAt).toLocaleString("uk-UA")}</span>
                <span className="muted small report-status">{STATUS_LABELS[r.status]}</span>
              </div>
              <h2 className="report-title">{r.title}</h2>
              <p className="report-summary">{r.summary}</p>
              <details>
                <summary className="muted small">контекст</summary>
                <dl className="report-context small">
                  <dt>сторінка</dt>
                  <dd>
                    {r.context.page.route || "—"}
                    {r.context.page.deckId ? ` · ${r.context.page.deckId}` : ""}
                  </dd>
                  <dt>тон</dt>
                  <dd>{r.context.tone}</dd>
                  <dt>оцінки</dt>
                  <dd className="mono">
                    {Object.entries(r.context.scores ?? {})
                      .sort((a, b) => b[1] - a[1])
                      .map(([k, v]) => `${k} ${v.toFixed(2)}`)
                      .join(" · ")}
                    {` · про mneme ${r.context.aboutMneme.toFixed(2)} · ціль ${r.context.hasTarget.toFixed(2)}`}
                  </dd>
                  {r.context.clientErrors && r.context.clientErrors.length > 0 && (
                    <>
                      <dt>невдалі запити</dt>
                      <dd className="mono">
                        {r.context.clientErrors.map((c, i) => (
                          <div key={i}>
                            {c.method} {c.path} → {c.status || "мережа"}
                          </div>
                        ))}
                      </dd>
                    </>
                  )}
                  {r.context.toolErrors && r.context.toolErrors.length > 0 && (
                    <>
                      <dt>помилки дій</dt>
                      <dd className="mono">{r.context.toolErrors.join("\n")}</dd>
                    </>
                  )}
                  {r.context.messages && r.context.messages.length > 0 && (
                    <>
                      <dt>розмова</dt>
                      <dd className="report-messages">{r.context.messages.join("\n")}</dd>
                    </>
                  )}
                  <dt>користувач</dt>
                  <dd className="mono">{r.userId}</dd>
                  {r.context.appVersion && (
                    <>
                      <dt>версія</dt>
                      <dd>{r.context.appVersion}</dd>
                    </>
                  )}
                  {r.context.userAgent && (
                    <>
                      <dt>браузер</dt>
                      <dd>{r.context.userAgent}</dd>
                    </>
                  )}
                </dl>
              </details>
              <div className="row start">
                {(["seen", "fixed", "wontfix"] as const)
                  .filter((s) => s !== r.status)
                  .map((s) => (
                    <button key={s} className="ghost" onClick={() => void setStatus(r, s)}>
                      {s === "seen" ? "переглянуто" : s === "fixed" ? "виправлено" : "не виправлятимемо"}
                    </button>
                  ))}
                {r.id === selected && (
                  <button className="link" onClick={() => navigate({ page: "reports", id: null })}>
                    зняти виділення
                  </button>
                )}
              </div>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
