import { useState } from "react";
import { isValidUserId } from "../lib/user";

type Props = {
  userId: string;
  onChange: (id: string) => void;
};

export function UserBadge({ userId, onChange }: Props) {
  const [open, setOpen] = useState(false);
  const [draft, setDraft] = useState(userId);

  const valid = isValidUserId(draft.trim());

  if (!open) {
    return (
      <button
        className="user"
        title={userId}
        onClick={() => {
          setDraft(userId);
          setOpen(true);
        }}
      >
        {userId.slice(0, 8)}
      </button>
    );
  }

  return (
    <form
      className="user-edit"
      onSubmit={(e) => {
        e.preventDefault();
        if (!valid) return;
        onChange(draft.trim());
        setOpen(false);
      }}
    >
      <input
        className={valid ? "field mono" : "field mono invalid"}
        value={draft}
        onChange={(e) => setDraft(e.target.value)}
        onKeyDown={(e) => e.key === "Escape" && setOpen(false)}
        autoFocus
        spellCheck={false}
        aria-label="user id"
      />
      <button type="button" className="link" onClick={() => setDraft(crypto.randomUUID())}>
        новий
      </button>
      <button type="submit" className="link" disabled={!valid}>
        ок
      </button>
    </form>
  );
}
