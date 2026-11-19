import { useMemo, useState } from "react";
import type { Api, Association, Poem } from "../lib/api";
import { linesOf, stanzasOf, stripStress, type Drawing } from "../lib/poetry";
import { ConfirmDialog } from "./DeckBrowser";
import { Icon, Modal } from "./Modal";
import { DrawingView, emptyDrawing, SketchCanvas } from "./Sketch";

type Props = {
  api: Api;
  poem: Poem;
  associations: Association[];
  onChanged: () => Promise<void>;
  onError: (e: unknown) => void;
};

type Editing = { association: Association | null; start: number; end: number };

const MAX_RANGE = 8;

export function PicturesView({ api, poem, associations, onChanged, onError }: Props) {
  const [editing, setEditing] = useState<Editing | null>(null);
  const [removing, setRemoving] = useState<Association | null>(null);
  const stanzas = useMemo(() => stanzasOf(poem.text, poem.stanzaKeys), [poem.text, poem.stanzaKeys]);
  const attached = associations.filter((a) => !a.detached);
  const detached = associations.filter((a) => a.detached);
  const byStart = new Map(attached.map((a) => [a.lineStart, a]));
  const covered = new Set(attached.flatMap((a) => (a.lineEnd > a.lineStart ? Array.from({ length: a.lineEnd - a.lineStart }, (_, i) => a.lineStart + i + 1) : [])));

  return (
    <div className="stack pictures">
      <p className="muted small">
        Намалюйте асоціацію до рядка, і на етапі «малюнки» цей рядок буде заховано за вашим малюнком. Один малюнок може охоплювати до {MAX_RANGE} рядків.
      </p>

      {detached.length > 0 && (
        <div className="panel detached">
          <p className="small">
            Текст вірша змінився, тому ці малюнки втратили свої рядки. Прив'яжіть їх заново або видаліть.
          </p>
          <ul className="picture-grid">
            {detached.map((a) => (
              <li key={a.id} className="picture-cell">
                <button className="picture-thumb" onClick={() => setEditing({ association: a, start: a.lineStart, end: a.lineEnd })}>
                  <DrawingView drawing={a.drawing} />
                </button>
              </li>
            ))}
          </ul>
        </div>
      )}

      <div className="verse pictures-verse">
        {stanzas.map((s) => (
          <div key={s.index} className="stanza">
            <div className="stanza-lines">
              {s.lines.map((l) => {
                const a = byStart.get(l.index);
                if (covered.has(l.index)) return null;
                return (
                  <div key={l.index} className={a ? "picture-line has-picture" : "picture-line"}>
                    <div className="picture-text">
                      {(a ? linesOf(poem.text).slice(a.lineStart, a.lineEnd + 1) : [l]).map((x) => (
                        <p key={x.index} className="verse-line">
                          {stripStress(x.text)}
                        </p>
                      ))}
                    </div>
                    {a ? (
                      <button className="picture-thumb small-thumb" onClick={() => setEditing({ association: a, start: a.lineStart, end: a.lineEnd })} aria-label="змінити малюнок">
                        <DrawingView drawing={a.drawing} />
                      </button>
                    ) : (
                      <button className="ghost add-picture" onClick={() => setEditing({ association: null, start: l.index, end: l.index })} aria-label="намалювати асоціацію">
                        <Icon name="brush" size={16} />
                      </button>
                    )}
                  </div>
                );
              })}
            </div>
          </div>
        ))}
      </div>

      {editing && (
        <SketchDialog
          poem={poem}
          editing={editing}
          onClose={() => setEditing(null)}
          onDelete={editing.association ? () => setRemoving(editing.association) : undefined}
          onSave={async (start, end, drawing) => {
            if (editing.association) {
              await api.poetry.updateAssociation(editing.association.id, { lineStart: start, lineEnd: end, drawing });
            } else {
              await api.poetry.createAssociation(poem.id, start, end, drawing);
            }
            await onChanged();
          }}
        />
      )}
      {removing && (
        <ConfirmDialog
          title="Видалити малюнок?"
          text="Малюнок зникне назавжди."
          confirm="видалити"
          onClose={() => setRemoving(null)}
          onConfirm={async () => {
            try {
              await api.poetry.removeAssociation(removing.id);
              setEditing(null);
              await onChanged();
            } catch (e) {
              onError(e);
            }
          }}
        />
      )}
    </div>
  );
}

function SketchDialog({ poem, editing, onClose, onSave, onDelete }: { poem: Poem; editing: Editing; onClose: () => void; onSave: (start: number, end: number, d: Drawing) => Promise<void>; onDelete?: () => void }) {
  const lines = useMemo(() => linesOf(poem.text), [poem.text]);
  const [drawing, setDrawing] = useState<Drawing>(editing.association?.drawing ?? emptyDrawing());
  const [start, setStart] = useState(Math.min(editing.start, lines.length - 1));
  const [end, setEnd] = useState(Math.min(editing.end, lines.length - 1));
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const save = async () => {
    setBusy(true);
    setError(null);
    try {
      await onSave(start, end, drawing);
      onClose();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      setBusy(false);
    }
  };

  return (
    <Modal
      title={editing.association ? "Малюнок-асоціація" : "Новий малюнок"}
      wide
      onClose={onClose}
      footer={
        <>
          {onDelete && (
            <button className="link danger-text" onClick={onDelete} style={{ marginRight: "auto" }}>
              видалити
            </button>
          )}
          <button className="ghost" onClick={onClose}>
            скасувати
          </button>
          <button className="primary" disabled={busy || drawing.strokes.length === 0} onClick={() => void save()}>
            {busy ? "…" : "зберегти"}
          </button>
        </>
      }
    >
      <div className="sketch-lines">
        <label className="field-label">
          <span className="small muted">від рядка</span>
          <select
            className="field"
            value={start}
            onChange={(e) => {
              const v = Number(e.target.value);
              setStart(v);
              if (end < v || end - v >= MAX_RANGE) setEnd(v);
            }}
          >
            {lines.map((l) => (
              <option key={l.index} value={l.index}>
                {l.index + 1}. {stripStress(l.text).slice(0, 60)}
              </option>
            ))}
          </select>
        </label>
        <label className="field-label">
          <span className="small muted">до рядка</span>
          <select className="field" value={end} onChange={(e) => setEnd(Number(e.target.value))}>
            {lines.slice(start, start + MAX_RANGE).map((l) => (
              <option key={l.index} value={l.index}>
                {l.index + 1}. {stripStress(l.text).slice(0, 60)}
              </option>
            ))}
          </select>
        </label>
      </div>
      <blockquote className="sketch-quote">
        {lines.slice(start, end + 1).map((l) => (
          <p key={l.index}>{stripStress(l.text)}</p>
        ))}
      </blockquote>
      <SketchCanvas value={drawing} onChange={setDrawing} />
      {error && <p className="form-error">{error}</p>}
    </Modal>
  );
}
