'use client';

import { useEffect } from 'react';
import { useRouter } from 'next/navigation';
import { useAuthStore } from '@/lib/stores/auth';
import { AuthAPI } from '@/lib/api/services';
import { setAccessToken, getAccessToken } from '@/lib/api/client';
import { toast } from 'sonner';

export function useAuth() {
  const { user, hydrated, setSession, logoutLocal } = useAuthStore();
  const router = useRouter();

  const login = async (email: string, password: string) => {
    const data = await AuthAPI.login({ email, password });
    setSession(data.user, data.access_token);
    toast.success('Добро пожаловать в AITU SuperApp');
  };

  const logout = async () => {
    try {
      await AuthAPI.logout();
    } catch {
      // ignore — proceed with local logout anyway
    }
    logoutLocal();
    toast.success('Вы вышли из аккаунта');
    router.push('/login');
  };

  const reloadMe = async () => {
    try {
      const me = await AuthAPI.me();
      setSession(me);
    } catch {
      logoutLocal();
    }
  };

  return { user, hydrated, login, logout, reloadMe };
}

export function useRequireAuth() {
  const router = useRouter();
  const { user, hydrated } = useAuthStore();

  useEffect(() => {
    if (!hydrated) return;
    if (!user && !getAccessToken()) {
      router.replace('/login');
    }
  }, [user, hydrated, router]);

  return { user, hydrated };
}
