import { card } from "../lib/ui";

/** Base placeholder block. Pass sizing and rounding through className. */
export function Skeleton({ className = "" }: { className?: string }) {
  return <div aria-hidden="true" className={`rounded-full bg-neutral-800/70 motion-safe:animate-pulse ${className}`} />;
}

/** Wraps placeholders so screen readers hear one "Loading" instead of nothing. */
function Loading({ className, children }: { className?: string; children: React.ReactNode }) {
  return (
    <div role="status" className={className}>
      <span className="sr-only">Loading</span>
      {children}
    </div>
  );
}

/** Placeholder rows for the dashboard link list; same grid as the real rows. */
export function LinkRowsSkeleton({ rows = 5 }: { rows?: number }) {
  return (
    <Loading className="divide-y divide-neutral-900">
      {Array.from({ length: rows }, (_, i) => (
        <div key={i} className="grid grid-cols-[28px_minmax(0,1fr)] items-center gap-x-4 gap-y-2 px-4 py-3 md:grid-cols-[28px_minmax(0,1fr)_90px_70px_160px]">
          <Skeleton className="h-4 w-4 rounded-md" />
          <div className="min-w-0 space-y-2 py-0.5">
            <Skeleton className="h-3.5 w-40 max-w-full" />
            <Skeleton className="h-3 w-3/4" />
            <Skeleton className="h-2.5 w-20" />
          </div>
          <div className="col-start-2 flex items-center justify-between gap-3 md:contents">
            <Skeleton className="h-3.5 w-8" />
            <Skeleton className="h-5 w-9" />
            <div className="flex justify-end gap-2">
              <Skeleton className="h-7 w-7" />
              <Skeleton className="h-7 w-7" />
              <Skeleton className="h-7 w-7" />
            </div>
          </div>
        </div>
      ))}
    </Loading>
  );
}

/** Shown while the session is being checked, in the shape of the dashboard. */
export function DashboardSkeleton() {
  return (
    <Loading className="mx-auto w-full max-w-5xl space-y-6 px-4 pb-16 sm:px-6">
      <div className="space-y-2">
        <Skeleton className="h-3 w-20" />
        <Skeleton className="h-7 w-36" />
      </div>
      <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
        {Array.from({ length: 4 }, (_, i) => (
          <div key={i} className={`${card} space-y-3 p-4`}>
            <Skeleton className="h-3 w-16" />
            <Skeleton className="h-6 w-12" />
          </div>
        ))}
      </div>
      <Skeleton className="h-10 w-full" />
      <div className={`${card} overflow-hidden`}>
        <LinkRowsSkeleton />
      </div>
    </Loading>
  );
}

/** Shown while the session is being checked, in the shape of the settings page. */
export function SettingsSkeleton() {
  return (
    <Loading className="mx-auto w-full max-w-xl space-y-6 px-4 pb-16 sm:px-6">
      <div className="space-y-2">
        <Skeleton className="h-3 w-20" />
        <Skeleton className="h-7 w-36" />
      </div>
      {Array.from({ length: 2 }, (_, i) => (
        <div key={i} className={`${card} space-y-3 p-5`}>
          <Skeleton className="h-3 w-24" />
          <Skeleton className="h-10 w-full" />
          <Skeleton className="h-10 w-full" />
        </div>
      ))}
    </Loading>
  );
}

/** Placeholder for the analytics drawer body. */
export function AnalyticsSkeleton() {
  return (
    <Loading className="space-y-4">
      <div className="grid grid-cols-2 gap-3">
        <Skeleton className="h-20 w-full rounded-2xl" />
        <Skeleton className="h-20 w-full rounded-2xl" />
      </div>
      <Skeleton className="h-40 w-full rounded-2xl" />
      <Skeleton className="h-28 w-full rounded-2xl" />
      <Skeleton className="h-28 w-full rounded-2xl" />
    </Loading>
  );
}
