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
          <div className="account-head">
            {user.avatarUrl ? (
              <img className="avatar big" src={user.avatarUrl} alt="" referrerPolicy="no-referrer" />
            ) : (
              <span className="avatar big">{initials(user.displayName)}</span>
            )}
            <span className="account-name">{user.displayName}</span>
          </div>
          <div className="account-items">
            <a className="account-item" role="menuitem" {...linkProps({ page: "billing", checkout: null })} onClickCapture={() => setOpen(false)}>
              <MenuIcon d="M3 6.5A1.5 1.5 0 0 1 4.5 5h15A1.5 1.5 0 0 1 21 6.5v11a1.5 1.5 0 0 1-1.5 1.5h-15A1.5 1.5 0 0 1 3 17.5zM3 10h18M7 15h3" />
              Підписка
            </a>
            {user.role === "admin" && (
              <a className="account-item" role="menuitem" {...linkProps({ page: "admin", q: "" })} onClickCapture={() => setOpen(false)}>
                <MenuIcon d="M12 3l8 3v6c0 4.5-3.4 8.3-8 9-4.6-.7-8-4.5-8-9V6z" />
                Адмінка
              </a>
            )}
          </div>
          <div className="account-items">
            <button className="account-item" role="menuitem" disabled={busy} onClick={() => void signOut()}>
              <MenuIcon d="M15 4h3a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2h-3M10 17l5-5-5-5M15 12H3" />
              Вийти
            </button>
          </div>
        </div>
      )}
    </div>
  );
}

function MenuIcon({ d }: { d: string }) {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.8} strokeLinecap="round" strokeLinejoin="round" aria-hidden>
      <path d={d} />
    </svg>
  );
}
