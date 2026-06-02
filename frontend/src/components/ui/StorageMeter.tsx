import { formatBytes } from "../../lib/utils";

interface StorageMeterProps {
  used: number;
  quota: number;
}

export function StorageMeter({ used, quota }: StorageMeterProps) {
  const pct = Math.min(100, (used / quota) * 100);
  const color = pct > 90 ? "bg-red-500" : pct > 70 ? "bg-yellow-500" : "bg-brand-500";

  return (
    <div className="flex flex-col gap-1 w-full">
      <div className="flex justify-between text-xs text-gray-500">
        <span>{formatBytes(used)} использовано</span>
        <span>{formatBytes(quota)}</span>
      </div>
      <div className="h-1.5 w-full rounded-full bg-gray-200">
        <div className={`h-full rounded-full transition-all ${color}`} style={{ width: `${pct}%` }} />
      </div>
    </div>
  );
}
