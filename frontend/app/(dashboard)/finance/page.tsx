'use client';

import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { toast } from 'sonner';
import { Wallet, Plus, Loader2 } from 'lucide-react';
import { PageHeader } from '@/components/layout/page-header';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';
import { EmptyState } from '@/components/ui/empty-state';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Button } from '@/components/ui/button';
import { Badge, type BadgeProps } from '@/components/ui/badge';
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AdminAPI } from '@/lib/api/services';
import { paymentInitiateSchema, type PaymentInitiateInput } from '@/lib/validators';
import { formatCurrencyKZT, formatDateTime } from '@/lib/utils';
import { extractApiError } from '@/lib/api/client';

const statusVariant: Record<string, BadgeProps['variant']> = {
  success: 'success',
  pending: 'warning',
  failed: 'destructive',
};

export default function FinancePage() {
  const qc = useQueryClient();
  const [open, setOpen] = useState(false);

  const balance = useQuery({ queryKey: ['balance'], queryFn: AdminAPI.balance });
  const payments = useQuery({ queryKey: ['payments'], queryFn: AdminAPI.payments });

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<PaymentInitiateInput>({ resolver: zodResolver(paymentInitiateSchema) });

  const create = useMutation({
    mutationFn: (data: PaymentInitiateInput) => AdminAPI.initiatePayment(data),
    onSuccess: () => {
      toast.success('Оплата инициирована');
      qc.invalidateQueries({ queryKey: ['payments'] });
      qc.invalidateQueries({ queryKey: ['balance'] });
      setOpen(false);
      reset();
    },
    onError: (e) => toast.error('Ошибка', { description: extractApiError(e).message }),
  });

  return (
    <div className="space-y-6">
      <PageHeader
        title="Финансы"
        description="Оплата обучения и история транзакций"
        actions={
          <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger asChild>
              <Button>
                <Plus className="mr-2 h-4 w-4" />
                Новая оплата
              </Button>
            </DialogTrigger>
            <DialogContent>
              <DialogHeader>
                <DialogTitle>Создание платежа</DialogTitle>
              </DialogHeader>
              <form onSubmit={handleSubmit((d) => create.mutate(d))} className="space-y-3">
                <div className="space-y-2">
                  <Label htmlFor="amount">Сумма (KZT)</Label>
                  <Input id="amount" type="number" min={1} {...register('amount')} />
                  {errors.amount && <p className="text-xs text-destructive">{errors.amount.message}</p>}
                </div>
                <div className="space-y-2">
                  <Label htmlFor="purpose">Назначение</Label>
                  <Input id="purpose" placeholder="Оплата обучения, осенний семестр" {...register('purpose')} />
                  {errors.purpose && <p className="text-xs text-destructive">{errors.purpose.message}</p>}
                </div>
                <DialogFooter>
                  <Button type="submit" disabled={isSubmitting}>
                    {isSubmitting ? <Loader2 className="mr-2 h-4 w-4 animate-spin" /> : null}
                    Оплатить
                  </Button>
                </DialogFooter>
              </form>
            </DialogContent>
          </Dialog>
        }
      />

      <Card>
        <CardHeader>
          <CardDescription>Текущий баланс</CardDescription>
          <CardTitle className="text-4xl text-aitu-blue">
            {balance.isLoading ? <Skeleton className="h-10 w-48" /> : formatCurrencyKZT(balance.data?.balance ?? 0)}
          </CardTitle>
        </CardHeader>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>История транзакций</CardTitle>
        </CardHeader>
        <CardContent>
          {payments.isLoading ? (
            <Skeleton className="h-64 w-full" />
          ) : !payments.data || payments.data.length === 0 ? (
            <EmptyState icon={Wallet} title="Транзакций пока нет" />
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Дата</TableHead>
                  <TableHead>Назначение</TableHead>
                  <TableHead>Сумма</TableHead>
                  <TableHead>Статус</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {payments.data.map((t) => (
                  <TableRow key={t.id}>
                    <TableCell>{formatDateTime(t.created_at)}</TableCell>
                    <TableCell>{t.purpose}</TableCell>
                    <TableCell className="font-medium">{formatCurrencyKZT(t.amount)}</TableCell>
                    <TableCell>
                      <Badge variant={statusVariant[t.status] ?? 'secondary'}>{t.status}</Badge>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
