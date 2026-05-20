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
import { verifySchema, type VerifyInput } from '@/lib/validators';
import { AuthAPI } from '@/lib/api/services';
import { extractApiError } from '@/lib/api/client';

export default function VerifyPageWrapper() {
  return (
    <Suspense fallback={null}>
      <VerifyPage />
    </Suspense>
  );
}

function VerifyPage() {
  const router = useRouter();
  const search = useSearchParams();
  const defaultEmail = search.get('email') || '';
  const [submitting, setSubmitting] = useState(false);

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<VerifyInput>({
    resolver: zodResolver(verifySchema),
    defaultValues: { email: defaultEmail, code: '' },
  });

  const onSubmit = async (data: VerifyInput) => {
    setSubmitting(true);
    try {
      await AuthAPI.verifyEmail(data);
      toast.success('Email подтверждён. Войди в аккаунт.');
      router.push(`/login?next=/dashboard`);
    } catch (e) {
      const err = extractApiError(e);
      toast.error('Не удалось подтвердить', { description: err.message });
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <Card className="border-white/20 bg-white/95 shadow-2xl">
      <CardHeader>
        <CardTitle>Подтверждение email</CardTitle>
        <CardDescription>Введи 6-значный код из письма</CardDescription>
      </CardHeader>
      <CardContent>
        <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="email">Email</Label>
            <Input id="email" type="email" {...register('email')} />
            {errors.email && <p className="text-xs text-destructive">{errors.email.message}</p>}
          </div>
          <div className="space-y-2">
            <Label htmlFor="code">Код</Label>
            <Input
              id="code"
              inputMode="numeric"
              maxLength={6}
              placeholder="123456"
              className="text-center font-mono text-lg tracking-[0.5em]"
              {...register('code')}
            />
            {errors.code && <p className="text-xs text-destructive">{errors.code.message}</p>}
          </div>

          <Button type="submit" className="w-full" disabled={submitting}>
            {submitting ? <Loader2 className="mr-2 h-4 w-4 animate-spin" /> : null}
            Подтвердить
          </Button>
        </form>

        <div className="mt-5 text-center text-sm">
          <Link href="/login" className="text-aitu-blue hover:underline">
            ← Назад ко входу
          </Link>
        </div>
      </CardContent>
    </Card>
  );
}
