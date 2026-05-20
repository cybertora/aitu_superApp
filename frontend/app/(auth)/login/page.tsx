'use client';

import { Suspense, useState } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import Link from 'next/link';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { toast } from 'sonner';
import { Loader2 } from 'lucide-react';

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { loginSchema, type LoginInput } from '@/lib/validators';
import { useAuth } from '@/lib/hooks/use-auth';
import { extractApiError } from '@/lib/api/client';

export default function LoginPageWrapper() {
  return (
    <Suspense fallback={null}>
      <LoginPage />
    </Suspense>
  );
}

function LoginPage() {
  const router = useRouter();
  const search = useSearchParams();
  const next = search.get('next') || '/dashboard';
  const { login } = useAuth();
  const [submitting, setSubmitting] = useState(false);

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<LoginInput>({ resolver: zodResolver(loginSchema) });

  const onSubmit = async (data: LoginInput) => {
    setSubmitting(true);
    try {
      await login(data.email, data.password);
      router.replace(next);
    } catch (e) {
      const err = extractApiError(e);
      toast.error('Не удалось войти', { description: err.message });
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <Card className="border-white/20 bg-white/95 shadow-2xl">
      <CardHeader>
        <CardTitle>Вход</CardTitle>
        <CardDescription>Используй корпоративный email AITU</CardDescription>
      </CardHeader>
      <CardContent>
        <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="email">Email</Label>
            <Input id="email" type="email" placeholder="name@astanait.edu.kz" autoComplete="email" {...register('email')} />
            {errors.email && <p className="text-xs text-destructive">{errors.email.message}</p>}
          </div>
          <div className="space-y-2">
            <Label htmlFor="password">Пароль</Label>
            <Input id="password" type="password" autoComplete="current-password" {...register('password')} />
            {errors.password && <p className="text-xs text-destructive">{errors.password.message}</p>}
          </div>
          <Button type="submit" className="w-full" disabled={submitting}>
            {submitting ? <Loader2 className="mr-2 h-4 w-4 animate-spin" /> : null}
            Войти
          </Button>
        </form>

        <div className="mt-5 flex flex-col gap-2 text-center text-sm">
          <Link href="/register" className="text-aitu-blue hover:underline">
            Нет аккаунта? Зарегистрироваться
          </Link>
          <Link href="/verify" className="text-muted-foreground hover:underline">
            Подтвердить email кодом
          </Link>
        </div>
      </CardContent>
    </Card>
  );
}
