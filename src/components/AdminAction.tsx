import { useState, type ReactNode } from "react";
import type { Api } from "../lib/api";
import { ACTION_LABELS, reasonProblem, type ActionInput, type AdminAction } from "../lib/admin";
import { Modal } from "./Modal";

type Field = "plan" | "until" | "quota" | "confirm";

type Props = {
  api: Api;
  userId: string;
  action: AdminAction;
  input?: Omit<ActionInput, "reason">;
  fields?: Field[];
  danger?: boolean;
  description?: ReactNode;
  label?: string;
  onDone: () => void;
};

function inDays(days: number): string {
  const d = new Date(Date.now() + days * 86_400_000);
  return d.toISOString().slice(0, 10);
}

export function AdminActionButton(props: Props) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <button className={props.danger ? "link danger" : "link"} onClick={() => setOpen(true)}>
        {props.label ?? ACTION_LABELS[props.action]}
      </button>
      {open && <AdminActionDialog {...props} onClose={() => setOpen(false)} />}
    </>
  );
}

function AdminActionDialog({ api, userId, action, input, fields = [], danger, description, onDone, onClose }: Props & { onClose: () => void }) {
  const [reason, setReason] = useState("");
  const [plan, setPlan] = useState("plus");
  const [until, setUntil] = useState(inDays(30));
  const [quotaMiB, setQuotaMiB] = useState("1024");
  const [clearQuota, setClearQuota] = useState(false);
  const [confirm, setConfirm] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const submit = async () => {
    const problem = reasonProblem(reason);
    if (problem) {
      setError(problem);
      return;
    }
    const body: ActionInput = { ...input, reason: reason.trim() };
    if (fields.includes("plan")) body.plan = plan;
    if (fields.includes("until")) body.until = new Date(`${until}T23:59:59`).toISOString();
    if (fields.includes("quota")) {
      body.clearQuota = clearQuota;
      if (!clearQuota) body.quotaBytes = Math.round(Number(quotaMiB) * 1024 * 1024);
    }
    if (fields.includes("confirm")) body.confirm = confirm.trim();
    setBusy(true);
    setError(null);
    try {
      await api.admin.act(userId, action, body);
      onClose();
      onDone();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Modal
      title={ACTION_LABELS[action]}
      onClose={onClose}
      footer={
        <>
          <button className="ghost" onClick={onClose}>
            скасувати
          </button>
          <button className={danger ? "primary danger" : "primary"} disabled={busy} onClick={() => void submit()}>
            {ACTION_LABELS[action]}
          </button>
        </>
      }
    >
      <div className="admin-form">
        {description && <p className="muted">{description}</p>}
        {fields.includes("plan") && (
          <label>
            план
            <select className="field" value={plan} onChange={(e) => setPlan(e.target.value)}>
              <option value="plus">Plus</option>
              <option value="pro">Pro</option>
            </select>
          </label>
        )}
        {fields.includes("until") && (
          <label>
            діє до
            <input className="field" type="date" value={until} min={inDays(1)} onChange={(e) => setUntil(e.target.value)} />
          </label>
        )}
        {fields.includes("quota") && (
          <>
            <label className="admin-row">
              <input type="checkbox" checked={clearQuota} onChange={(e) => setClearQuota(e.target.checked)} />
              повернути квоту плану
            </label>
            {!clearQuota && (
              <label>
                квота, МіБ
                <input className="field" type="number" min={1} value={quotaMiB} onChange={(e) => setQuotaMiB(e.target.value)} />
              </label>
            )}
          </>
        )}
        {fields.includes("confirm") && (
          <label>
            щоб підтвердити, вставте id користувача
            <input className="field admin-mono" value={confirm} onChange={(e) => setConfirm(e.target.value)} placeholder={userId} />
          </label>
        )}
        <label>
          причина (бачать лише адміни)
          <textarea className="field" rows={3} value={reason} maxLength={500} onChange={(e) => setReason(e.target.value)} autoFocus />
        </label>
        {error && <p className="form-error">{error}</p>}
      </div>
    </Modal>
  );
}
