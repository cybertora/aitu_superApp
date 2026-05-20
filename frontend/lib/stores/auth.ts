'use client';

import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import type { User } from '@/lib/api/types';
import { setAccessToken } from '@/lib/api/client';

interface AuthState {
  user: User | null;
  hydrated: boolean;
  setSession: (user: User | null, accessToken?: string | null) => void;
  logoutLocal: () => void;
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      user: null,
      hydrated: false,
      setSession: (user, accessToken) => {
        if (typeof accessToken !== 'undefined') setAccessToken(accessToken);
        set({ user, hydrated: true });
      },
      logoutLocal: () => {
        setAccessToken(null);
        set({ user: null, hydrated: true });
      },
    }),
    {
      name: 'aitu-auth',
      partialize: (state) => ({ user: state.user }),
      onRehydrateStorage: () => (state) => {
        if (state) state.hydrated = true;
      },
    },
  ),
);
