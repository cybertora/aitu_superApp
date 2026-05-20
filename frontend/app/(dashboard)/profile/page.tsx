'use client';

import { useEffect } from 'react';
import { useMutation } from '@tanstack/react-query';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { toast } from 'sonner';
import { Loader2 } from 'lucide-react';
import { PageHeader } from '@/components/layout/page-header';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { AdminAPI } from '@/lib/api/services';
import { profileUpdateSchema, type ProfileUpdateInput } from '@/lib/validators';
import { useAuthStore } from '@/lib/stores/auth';
import { useAuth } from '@/lib/hooks/use-auth';
import { extractApiError } from '@/lib/api/client';
import { initialsOf } from '@/lib/utils';

export default function ProfilePage() {
  const { user } = useAuthStore();
  const { reloadMe } = useAuth();

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<ProfileUpdateInput>({
    resolver: zodResolver(profileUpdateSchema),
    defaultValues: { full_name: '', phone: '', avatar_url: '' },
  });

  useEffect(() => {
    if (user) {
      reset({
        full_name: user.full_name ?? '',
        phone: user.phone ?? '',
        avatar_url: user.avatar_url ?? '',
      });
    }
  }, [user, reset]);

  const update = useMutation({
    mutationFn: (d: ProfileUpdateInput) => AdminAPI.updateProfile(d),
    onSuccess: async () => {
      toast.success('Профиль обновлён');
      await reloadMe();
    },
    onError: (e) => toast.error('Ошибка', { description: extractApiError(e).message }),
  });

  if (!user) return null;

  return (
    <div className="space-y-6">
      <PageHeader title="Профиль" description="Личные данные и контактная информация" />

      <div className="grid gap-4 md:grid-cols-3">
        <Card>
          <CardHeader>
            <CardTitle>Аккаунт</CardTitle>
            <CardDescription>{user.email}</CardDescription>
          </CardHeader>
          <CardContent className="flex flex-col items-center gap-3 pt-4">
            <div className="flex h-24 w-24 items-center justify-center rounded-full bg-aitu-blue text-2xl font-bold text-white">
              {initialsOf(user.full_name)}
            </div>
            <Badge variant="warning" className="uppercase">{user.role}</Badge>
            <p className="text-center text-xs text-muted-foreground">
              ID: <span className="font-mono">{user.id}</span>
            </p>
          </CardContent>
        </Card>

        <Card className="md:col-span-2">
          <CardHeader>
            <CardTitle>Редактирование</CardTitle>
          </CardHeader>
          <CardContent>
            <form onSubmit={handleSubmit((d) => update.mutate(d))} className="space-y-4">
              <div className="space-y-2">
                <Label htmlFor="full_name">ФИО</Label>
                <Input id="full_name" {...register('full_name')} />
                {errors.full_name && <p className="text-xs text-destructive">{errors.full_name.message}</p>}
              </div>
              <div className="space-y-2">
                <Label htmlFor="phone">Телефон</Label>
                <Input id="phone" placeholder="+7 700 000 0000" {...register('phone')} />
                {errors.phone && <p className="text-xs text-destructive">{errors.phone.message}</p>}
              </div>
              <div className="space-y-2">
                <Label htmlFor="avatar_url">Ссылка на аватар</Label>
                <Input id="avatar_url" placeholder="https://…" {...register('avatar_url')} />
                {errors.avatar_url && <p className="text-xs text-destructive">{errors.avatar_url.message}</p>}
              </div>
              <Button type="submit" disabled={isSubmitting}>
                {isSubmitting ? <Loader2 className="mr-2 h-4 w-4 animate-spin" /> : null}
                Сохранить
              </Button>
            </form>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
