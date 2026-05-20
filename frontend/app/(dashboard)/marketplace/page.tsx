'use client';

import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { toast } from 'sonner';
import { ShoppingBag, Plus, Loader2 } from 'lucide-react';
import { PageHeader } from '@/components/layout/page-header';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';
import { EmptyState } from '@/components/ui/empty-state';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import { Label } from '@/components/ui/label';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { CommAPI } from '@/lib/api/services';
import { marketplaceAdSchema, type MarketplaceAdInput } from '@/lib/validators';
import { formatCurrencyKZT, formatDateTime } from '@/lib/utils';
import { extractApiError } from '@/lib/api/client';

const CATEGORIES = [
  { value: 'books', label: 'Учебники' },
  { value: 'electronics', label: 'Электроника' },
  { value: 'tutoring', label: 'Репетиторство' },
  { value: 'other', label: 'Другое' },
];

export default function MarketplacePage() {
  const qc = useQueryClient();
  const [open, setOpen] = useState(false);

  const ads = useQuery({ queryKey: ['marketplace'], queryFn: CommAPI.marketplace });

  const {
    register,
    handleSubmit,
    setValue,
    watch,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<MarketplaceAdInput>({
    resolver: zodResolver(marketplaceAdSchema),
    defaultValues: { title: '', description: '', price: 0, category: '' },
  });

  const category = watch('category');

  const create = useMutation({
    mutationFn: (d: MarketplaceAdInput) => CommAPI.createAd(d),
    onSuccess: () => {
      toast.success('Объявление опубликовано');
      qc.invalidateQueries({ queryKey: ['marketplace'] });
      setOpen(false);
      reset();
    },
    onError: (e) => toast.error('Ошибка', { description: extractApiError(e).message }),
  });

  return (
    <div className="space-y-6">
      <PageHeader
        title="Маркетплейс"
        description="Доска объявлений студентов AITU"
        actions={
          <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger asChild>
              <Button>
                <Plus className="mr-2 h-4 w-4" />
                Новое объявление
              </Button>
            </DialogTrigger>
            <DialogContent>
              <DialogHeader>
                <DialogTitle>Создание объявления</DialogTitle>
              </DialogHeader>
              <form onSubmit={handleSubmit((d) => create.mutate(d))} className="space-y-3">
                <div className="space-y-2">
                  <Label htmlFor="title">Заголовок</Label>
                  <Input id="title" {...register('title')} />
                  {errors.title && <p className="text-xs text-destructive">{errors.title.message}</p>}
                </div>
                <div className="space-y-2">
                  <Label htmlFor="description">Описание</Label>
                  <Textarea id="description" {...register('description')} />
                  {errors.description && <p className="text-xs text-destructive">{errors.description.message}</p>}
                </div>
                <div className="grid grid-cols-2 gap-2">
                  <div className="space-y-2">
                    <Label htmlFor="price">Цена (KZT)</Label>
                    <Input id="price" type="number" min={0} {...register('price')} />
                    {errors.price && <p className="text-xs text-destructive">{errors.price.message}</p>}
                  </div>
                  <div className="space-y-2">
                    <Label>Категория</Label>
                    <Select value={category} onValueChange={(v) => setValue('category', v, { shouldValidate: true })}>
                      <SelectTrigger><SelectValue placeholder="Выбери" /></SelectTrigger>
                      <SelectContent>
                        {CATEGORIES.map((c) => <SelectItem key={c.value} value={c.value}>{c.label}</SelectItem>)}
                      </SelectContent>
                    </Select>
                    <input type="hidden" {...register('category')} />
                    {errors.category && <p className="text-xs text-destructive">{errors.category.message}</p>}
                  </div>
                </div>
                <DialogFooter>
                  <Button type="submit" disabled={isSubmitting}>
                    {isSubmitting ? <Loader2 className="mr-2 h-4 w-4 animate-spin" /> : null}
                    Опубликовать
                  </Button>
                </DialogFooter>
              </form>
            </DialogContent>
          </Dialog>
        }
      />

      {ads.isLoading ? (
        <Skeleton className="h-64 w-full" />
      ) : !ads.data || ads.data.length === 0 ? (
        <EmptyState icon={ShoppingBag} title="Объявлений нет" />
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {ads.data.map((a) => (
            <Card key={a.id}>
              <CardHeader>
                <div className="flex items-center justify-between">
                  <Badge variant="secondary">{a.category}</Badge>
                  <Badge variant="warning">{formatCurrencyKZT(a.price)}</Badge>
                </div>
                <CardTitle className="mt-2 text-base">{a.title}</CardTitle>
                <CardDescription className="line-clamp-3">{a.description}</CardDescription>
              </CardHeader>
              <CardContent className="text-xs text-muted-foreground">
                {a.author} · {formatDateTime(a.created_at)}
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
