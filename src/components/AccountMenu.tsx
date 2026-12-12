import { useEffect, useRef, useState } from "react";
import type { User } from "../lib/api";
import { initials } from "../lib/auth";
import { linkProps } from "../lib/route";

type Props = {
  user: User;
  onSignOut: () => Promise<void>;
};

export function AccountMenu({ user, onSignOut }: Props) {
  const [open, setOpen] = useState(false);
  const [busy, setBusy] = useState(false);
  const root = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    const onPointer = (e: PointerEvent) => {
      if (root.current && !root.current.contains(e.target as Node)) setOpen(false);
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setOpen(false);
    };
    document.addEventListener("pointerdown", onPointer);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("pointerdown", onPointer);
      document.removeEventListener("keydown", onKey);
    };
  }, [open]);

  const signOut = async () => {
    setBusy(true);
    try {
      await onSignOut();
    } finally {
      setBusy(false);
      setOpen(false);
    }
  };

  return (
    <div className="account" ref={root}>
      <button className="avatar-button" aria-haspopup="menu" aria-expanded={open} title={user.displayName} onClick={() => setOpen(!open)}>
        {user.avatarUrl ? (
          <img className="avatar" src={user.avatarUrl} alt="" referrerPolicy="no-referrer" />
        ) : (
          <span className="avatar">{initials(user.displayName)}</span>
        )}
      </button>
      {open && (
        <div className="account-menu" role="menu">
          <p className="account-name">{user.displayName}</p>
          <a className="link" role="menuitem" {...linkProps({ page: "billing", checkout: null })} onClickCapture={() => setOpen(false)}>
            підписка
          </a>
          {user.role === "admin" && (
            <a className="link" role="menuitem" {...linkProps({ page: "admin", q: "" })} onClickCapture={() => setOpen(false)}>
              адмінка
            </a>
          )}
          <button className="link" role="menuitem" disabled={busy} onClick={() => void signOut()}>
            вийти
          </button>
        </div>
      )}
    </div>
  );
}
