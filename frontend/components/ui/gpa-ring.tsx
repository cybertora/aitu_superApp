'use client';

import { cn } from '@/lib/utils';

interface GpaRingProps {
  value: number;
  max?: number;
  size?: number;
  className?: string;
}

export function GpaRing({ value, max = 4, size = 144, className }: GpaRingProps) {
  const safe = Math.max(0, Math.min(max, value));
  const pct = (safe / max) * 100;
  const stroke = 10;
  const radius = (size - stroke) / 2;
  const circ = 2 * Math.PI * radius;
  const offset = circ - (pct / 100) * circ;

  return (
    <div className={cn('relative inline-flex items-center justify-center', className)} style={{ width: size, height: size }}>
      <svg width={size} height={size} className="-rotate-90">
        <circle
          cx={size / 2}
          cy={size / 2}
          r={radius}
          stroke="hsl(var(--muted))"
          strokeWidth={stroke}
          fill="transparent"
        />
        <circle
          cx={size / 2}
          cy={size / 2}
          r={radius}
          stroke="#003DA5"
          strokeWidth={stroke}
          strokeLinecap="round"
          strokeDasharray={circ}
          strokeDashoffset={offset}
          fill="transparent"
          style={{ transition: 'stroke-dashoffset 600ms ease' }}
        />
      </svg>
      <div className="absolute inset-0 flex flex-col items-center justify-center">
        <span className="text-3xl font-bold text-aitu-blue">{safe.toFixed(2)}</span>
        <span className="text-xs text-muted-foreground">/ {max.toFixed(0)} GPA</span>
      </div>
    </div>
  );
}
