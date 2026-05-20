'use client';

import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { toast } from 'sonner';
import { Building2, Loader2, Plus } from 'lucide-react';
import { PageHeader } from '@/components/layout/page-header';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';
import { EmptyState } from '@/components/ui/empty-state';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import { Label } from '@/components/ui/label';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { CommAPI } from '@/lib/api/services';
import { coworkingBookSchema, type CoworkingBookInput } from '@/lib/validators';
import { formatDateTime } from '@/lib/utils';
import { extractApiError } from '@/lib/api/client';

export default function CoworkingPage() {
  const qc = useQueryClient();
  const [open, setOpen] = useState(false);

  const spaces = useQuery({ queryKey: ['coworking'], queryFn: CommAPI.coworking });
  const bookings = useQuery({ queryKey: ['cw-bookings'], queryFn: CommAPI.myBookings });

  const {
    register,
    handleSubmit,
    setValue,
    watch,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<CoworkingBookInput>({
    resolver: zodResolver(coworkingBookSchema),
    defaultValues: { space_id: '', start_at: '', end_at: '' },
  });

  const spaceId = watch('space_id');

  const book = useMutation({
    mutationFn: (data: CoworkingBookInput) =>
      CommAPI.book({
        space_id: data.space_id,
        start_at: new Date(data.start_at).toISOString(),
        end_at: new Date(data.end_at).toISOString(),
      }),
    onSuccess: () => {
      toast.success('Бронь оформлена');
      qc.invalidateQueries({ queryKey: ['cw-bookings'] });
      setOpen(false);
      reset();
    },
    onError: (e) => toast.error('Не удалось забронировать', { description: extractApiError(e).message }),
  });

  return (
    <div className="space-y-6">
      <PageHeader
        title="Коворкинг"
        description="Брони рабочих мест в кампусе"
        actions={
          <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger asChild>
              <Button>
                <Plus className="mr-2 h-4 w-4" />
                Новая бронь
              </Button>
            </DialogTrigger>
            <DialogContent>
              <DialogHeader>
                <DialogTitle>Бронирование</DialogTitle>
              </DialogHeader>
              <form onSubmit={handleSubmit((d) => book.mutate(d))} className="space-y-3">
                <div className="space-y-2">
                  <Label>Локация</Label>
                  <Select value={spaceId} onValueChange={(v) => setValue('space_id', v, { shouldValidate: true })}>
                    <SelectTrigger><SelectValue placeholder="Выбери место" /></SelectTrigger>
                    <SelectContent>
                      {(spaces.data ?? []).map((s) => (
                        <SelectItem key={s.id} value={s.id}>{s.name} (мест: {s.capacity})</SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  <input type="hidden" {...register('space_id')} />
                  {errors.space_id && <p className="text-xs text-destructive">{errors.space_id.message}</p>}
                </div>
                <div className="grid grid-cols-2 gap-2">
                  <div className="space-y-2">
                    <Label htmlFor="start_at">Начало</Label>
                    <Input id="start_at" type="datetime-local" {...register('start_at')} />
                    {errors.start_at && <p className="text-xs text-destructive">{errors.start_at.message}</p>}
                  </div>
                  <div className="space-y-2">
                    <Label htmlFor="end_at">Конец</Label>
                    <Input id="end_at" type="datetime-local" {...register('end_at')} />
                    {errors.end_at && <p className="text-xs text-destructive">{errors.end_at.message}</p>}
                  </div>
                </div>
                <DialogFooter>
                  <Button type="submit" disabled={isSubmitting}>
                    {isSubmitting ? <Loader2 className="mr-2 h-4 w-4 animate-spin" /> : null}
                    Забронировать
                  </Button>
                </DialogFooter>
              </form>
            </DialogContent>
          </Dialog>
        }
      />

      <div className="grid gap-4 md:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Доступные зоны</CardTitle>
            <CardDescription>Кампус AITU, корпуса A/B/C</CardDescription>
          </CardHeader>
          <CardContent className="space-y-2">
            {spaces.isLoading ? (
              <Skeleton className="h-32 w-full" />
            ) : !spaces.data || spaces.data.length === 0 ? (
              <EmptyState icon={Building2} title="Зоны не найдены" />
            ) : (
              spaces.data.map((s) => (
                <div key={s.id} className="flex items-center justify-between rounded-md border p-3">
                  <div>
                    <div className="font-medium">{s.name}</div>
                    <div className="text-xs text-muted-foreground">{s.amenities?.join(', ') || '—'}</div>
                  </div>
                  <Badge variant="secondary">мест: {s.capacity}</Badge>
                </div>
              ))
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Мои брони</CardTitle>
          </CardHeader>
          <CardContent className="space-y-2">
            {bookings.isLoading ? (
              <Skeleton className="h-32 w-full" />
            ) : !bookings.data || bookings.data.length === 0 ? (
              <EmptyState icon={Building2} title="Броней нет" />
            ) : (
              bookings.data.map((b) => (
                <div key={b.id} className="flex items-center justify-between rounded-md border p-3">
                  <div>
                    <div className="font-medium">{b.space_id}</div>
                    <div className="text-xs text-muted-foreground">
                      {formatDateTime(b.start_at)} → {formatDateTime(b.end_at)}
                    </div>
                  </div>
                  <Badge variant="success">{b.status}</Badge>
                </div>
              ))
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
