import { Outlet } from "react-router";

export function ComposePage() {
  return (
    <div className="fixed inset-0 z-40 animate-push-in overflow-y-auto overscroll-contain bg-background shadow-[-12px_0_32px_rgba(0,0,0,0.18)]">
      <Outlet />
    </div>
  );
}
