export function Atmosphere({ className }: { className?: string }) {
  return <div className={className ? `atmo ${className}` : "atmo"} aria-hidden />;
}
