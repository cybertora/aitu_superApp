'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { navItems } from './nav-items';
import { cn } from '@/lib/utils';
import { useAuthStore } from '@/lib/stores/auth';

export function Sidebar({ onNavigate }: { onNavigate?: () => void }) {
  const pathname = usePathname();
  const { user } = useAuthStore();

  return (
    <aside className="flex h-full flex-col bg-aitu-blue text-white">
      <div className="flex items-center gap-2 px-6 py-5">
        <div className="flex h-9 w-9 items-center justify-center rounded-md bg-aitu-yellow text-aitu-blue-dark font-bold">
          A
        </div>
        <div className="flex flex-col leading-tight">
          <span className="text-base font-bold">AITU SuperApp</span>
          <span className="text-xs text-white/70">Astana IT University</span>
        </div>
      </div>

      <nav className="flex-1 space-y-1 overflow-y-auto px-3 pb-4">
        {navItems
          .filter((item) => !item.roles || (user && item.roles.includes(user.role)))
          .map((item) => {
            const active = pathname === item.href || pathname.startsWith(item.href + '/');
            const Icon = item.icon;
            return (
              <Link
                key={item.href}
                href={item.href}
                onClick={onNavigate}
                className={cn(
                  'flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium transition-colors',
                  active
                    ? 'bg-aitu-yellow text-aitu-blue-dark'
                    : 'text-white/85 hover:bg-white/10 hover:text-white',
                )}
              >
                <Icon className="h-4 w-4" />
                <span>{item.label}</span>
              </Link>
            );
          })}
      </nav>

      <div className="border-t border-white/15 px-4 py-3 text-xs text-white/60">
        v1.0 · © {new Date().getFullYear()} AITU
      </div>
    </aside>
  );
}
