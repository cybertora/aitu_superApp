'use client';

import { useState } from 'react';
import { Menu, LogOut } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Sheet, SheetContent, SheetTrigger } from '@/components/ui/sheet';
import { Sidebar } from './sidebar';
import { ThemeToggle } from './theme-toggle';
import { useAuth } from '@/lib/hooks/use-auth';
import { initialsOf } from '@/lib/utils';

export function Topbar() {
  const [open, setOpen] = useState(false);
  const { user, logout } = useAuth();

  return (
    <header className="sticky top-0 z-30 flex h-14 items-center gap-3 border-b bg-background/95 px-4 backdrop-blur supports-[backdrop-filter]:bg-background/80">
      <Sheet open={open} onOpenChange={setOpen}>
        <SheetTrigger asChild>
          <Button variant="ghost" size="icon" className="md:hidden" aria-label="Открыть меню">
            <Menu className="h-5 w-5" />
          </Button>
        </SheetTrigger>
        <SheetContent side="left" className="w-72 bg-aitu-blue p-0 text-white">
          <Sidebar onNavigate={() => setOpen(false)} />
        </SheetContent>
      </Sheet>

      <h1 className="hidden text-base font-semibold md:block">AITU SuperApp</h1>

      <div className="ml-auto flex items-center gap-3">
        <ThemeToggle />
        {user ? (
          <div className="flex items-center gap-2">
            <div className="hidden flex-col text-right leading-tight sm:flex">
              <span className="text-sm font-medium">{user.full_name}</span>
              <span className="text-xs text-muted-foreground">{user.role}</span>
            </div>
            <div className="flex h-9 w-9 items-center justify-center rounded-full bg-aitu-blue text-sm font-semibold text-white">
              {initialsOf(user.full_name)}
            </div>
            <Button variant="ghost" size="icon" aria-label="logout" onClick={logout}>
              <LogOut className="h-4 w-4" />
            </Button>
          </div>
        ) : null}
      </div>
    </header>
  );
}
