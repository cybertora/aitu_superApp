'use client';

import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { toast } from 'sonner';
import { FileText, Plus, Loader2 } from 'lucide-react';
import { PageHeader } from '@/components/layout/page-header';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';
import { EmptyState } from '@/components/ui/empty-state';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Button } from '@/components/ui/button';
import { Badge, type BadgeProps } from '@/components/ui/badge';
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { AdminAPI } from '@/lib/api/services';
import { documentRequestSchema, type DocumentRequestInput } from '@/lib/validators';
import { formatDateTime } from '@/lib/utils';
import { extractApiError } from '@/lib/api/client';

const statusVariant: Record<string, BadgeProps['variant']> = {
  pending: 'warning',
  in_progress: 'secondary',
  ready: 'success',
  rejected: 'destructive',
};

const DOC_TYPES = [
  { value: 'study_cert', label: 'Справка об обучении' },
  { value: 'transcript', label: 'Транскрипт оценок' },
  { value: 'enroll_cert', label: 'Справка о зачислении' },
  { value: 'invoice', label: 'Счёт на оплату' },
];

export default function DocumentsPage() {
  const qc = useQueryClient();
  const [open, setOpen] = useState(false);

  const docs = useQuery({ queryKey: ['documents'], queryFn: AdminAPI.documents });

  const {
    register,
    handleSubmit,
    setValue,
    watch,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<DocumentRequestInput>({ resolver: zodResolver(documentRequestSchema), defaultValues: { doc_type: '', purpose: '' } });

  const docTypeValue = watch('doc_type');

  const create = useMutation({
    mutationFn: (data: DocumentRequestInput) => AdminAPI.requestDocument(data),
    onSuccess: () => {
      toast.success('Запрос отправлен в деканат');
      qc.invalidateQueries({ queryKey: ['documents'] });
      setOpen(false);
      reset();
    },
    onError: (e) => toast.error('Ошибка', { description: extractApiError(e).message }),
  });

  return (
    <div className="space-y-6">
      <PageHeader
        title="Справки"
        description="Заказывай справки и следи за статусом"
        actions={
          <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger asChild>
              <Button>
                <Plus className="mr-2 h-4 w-4" />
                Заказать справку
              </Button>
            </DialogTrigger>
            <DialogContent>
              <DialogHeader>
                <DialogTitle>Новый запрос</DialogTitle>
              </DialogHeader>
              <form onSubmit={handleSubmit((d) => create.mutate(d))} className="space-y-3">
                <div className="space-y-2">
                  <Label>Тип справки</Label>
                  <Select value={docTypeValue} onValueChange={(v) => setValue('doc_type', v, { shouldValidate: true })}>
                    <SelectTrigger><SelectValue placeholder="Выбери тип" /></SelectTrigger>
                    <SelectContent>
                      {DOC_TYPES.map((d) => <SelectItem key={d.value} value={d.value}>{d.label}</SelectItem>)}
                    </SelectContent>
                  </Select>
                  <input type="hidden" {...register('doc_type')} />
                  {errors.doc_type && <p className="text-xs text-destructive">{errors.doc_type.message}</p>}
                </div>
                <div className="space-y-2">
                  <Label htmlFor="purpose">Цель</Label>
                  <Textarea id="purpose" placeholder="Для предъявления в…" {...register('purpose')} />
                  {errors.purpose && <p className="text-xs text-destructive">{errors.purpose.message}</p>}
                </div>
                <DialogFooter>
                  <Button type="submit" disabled={isSubmitting}>
                    {isSubmitting ? <Loader2 className="mr-2 h-4 w-4 animate-spin" /> : null}
                    Отправить
                  </Button>
                </DialogFooter>
              </form>
            </DialogContent>
          </Dialog>
        }
      />

      <Card>
        <CardHeader>
          <CardTitle>Мои запросы</CardTitle>
        </CardHeader>
        <CardContent>
          {docs.isLoading ? (
            <Skeleton className="h-48 w-full" />
          ) : !docs.data || docs.data.length === 0 ? (
            <EmptyState icon={FileText} title="Запросов пока нет" />
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Создан</TableHead>
                  <TableHead>Тип</TableHead>
                  <TableHead>Цель</TableHead>
                  <TableHead>Статус</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {docs.data.map((d) => (
                  <TableRow key={d.id}>
                    <TableCell>{formatDateTime(d.created_at)}</TableCell>
                    <TableCell className="font-medium">{d.doc_type}</TableCell>
                    <TableCell className="max-w-md truncate">{d.purpose}</TableCell>
                    <TableCell>
                      <Badge variant={statusVariant[d.status] ?? 'secondary'}>{d.status}</Badge>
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
