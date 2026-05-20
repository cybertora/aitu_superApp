'use client';

import { useState } from 'react';
import { useRouter } from 'next/navigation';
import Link from 'next/link';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { toast } from 'sonner';
import { Loader2 } from 'lucide-react';

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { registerSchema, type RegisterInput } from '@/lib/validators';
import { AuthAPI } from '@/lib/api/services';
import { extractApiError } from '@/lib/api/client';

export default function RegisterPage() {
  const router = useRouter();
  const [submitting, setSubmitting] = useState(false);

  const {
    register,
    handleSubmit,
    formState: { errors },
    getValues,
  } = useForm<RegisterInput>({ resolver: zodResolver(registerSchema) });

  const onSubmit = async (data: RegisterInput) => {
    setSubmitting(true);
    try {
      await AuthAPI.register({
        email: data.email,
        full_name: data.full_name,
        password: data.password,
      });
      toast.success('Код подтверждения отправлен на твой email');
      router.push(`/verify?email=${encodeURIComponent(getValues('email'))}`);
    } catch (e) {
      const err = extractApiError(e);
      toast.error('Не удалось зарегистрироваться', { description: err.message });
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <Card className="border-white/20 bg-white/95 shadow-2xl">
      <CardHeader>
        <CardTitle>Регистрация</CardTitle>
        <CardDescription>Только @astanait.edu.kz</CardDescription>
      </CardHeader>
      <CardContent>
        <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="full_name">ФИО</Label>
            <Input id="full_name" placeholder="Иван Иванов" {...register('full_name')} />
            {errors.full_name && <p className="text-xs text-destructive">{errors.full_name.message}</p>}
          </div>
          <div className="space-y-2">
            <Label htmlFor="email">Email</Label>
            <Input id="email" type="email" placeholder="name@astanait.edu.kz" {...register('email')} />
            {errors.email && <p className="text-xs text-destructive">{errors.email.message}</p>}
          </div>
          <div className="space-y-2">
            <Label htmlFor="password">Пароль</Label>
            <Input id="password" type="password" autoComplete="new-password" {...register('password')} />
            {errors.password && <p className="text-xs text-destructive">{errors.password.message}</p>}
            <p className="text-xs text-muted-foreground">Минимум 8 символов, заглавная + строчная + цифра.</p>
          </div>
          <div className="space-y-2">
            <Label htmlFor="password_confirm">Повтори пароль</Label>
            <Input id="password_confirm" type="password" autoComplete="new-password" {...register('password_confirm')} />
            {errors.password_confirm && <p className="text-xs text-destructive">{errors.password_confirm.message}</p>}
          </div>

          <Button type="submit" className="w-full" disabled={submitting}>
            {submitting ? <Loader2 className="mr-2 h-4 w-4 animate-spin" /> : null}
            Создать аккаунт
          </Button>
        </form>

        <div className="mt-5 text-center text-sm">
          <Link href="/login" className="text-aitu-blue hover:underline">
            Уже зарегистрирован? Войти
          </Link>
        </div>
      </CardContent>
    </Card>
  );
}
