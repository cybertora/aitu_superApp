'use client';

import { useState } from 'react';
import { useMutation } from '@tanstack/react-query';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { toast } from 'sonner';
import { Loader2, Star } from 'lucide-react';
import { PageHeader } from '@/components/layout/page-header';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { CommAPI } from '@/lib/api/services';
import { feedbackSchema, type FeedbackInput } from '@/lib/validators';
import { cn } from '@/lib/utils';
import { extractApiError } from '@/lib/api/client';

const CATEGORIES = [
  { value: 'academic', label: 'Учебный процесс' },
  { value: 'infra', label: 'Инфраструктура' },
  { value: 'app', label: 'Приложение' },
  { value: 'other', label: 'Другое' },
];

export default function FeedbackPage() {
  const [rating, setRating] = useState(5);

  const {
    register,
    handleSubmit,
    setValue,
    watch,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<FeedbackInput>({
    resolver: zodResolver(feedbackSchema),
    defaultValues: { category: '', message: '', rating: 5 },
  });

  const category = watch('category');

  const send = useMutation({
    mutationFn: (d: FeedbackInput) => CommAPI.feedback(d),
    onSuccess: () => {
      toast.success('Спасибо! Твой отзыв сохранён');
      reset();
      setRating(5);
      setValue('rating', 5);
    },
    onError: (e) => toast.error('Ошибка', { description: extractApiError(e).message }),
  });

  return (
    <div className="space-y-6">
      <PageHeader title="Обратная связь" description="Помоги нам сделать AITU SuperApp лучше" />

      <Card className="max-w-2xl">
        <CardHeader>
          <CardTitle>Оставить отзыв</CardTitle>
          <CardDescription>Все отзывы анонимны для других пользователей</CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit((d) => send.mutate({ ...d, rating }))} className="space-y-4">
            <div className="space-y-2">
              <Label>Категория</Label>
              <Select value={category} onValueChange={(v) => setValue('category', v, { shouldValidate: true })}>
                <SelectTrigger><SelectValue placeholder="Выбери категорию" /></SelectTrigger>
                <SelectContent>
                  {CATEGORIES.map((c) => <SelectItem key={c.value} value={c.value}>{c.label}</SelectItem>)}
                </SelectContent>
              </Select>
              <input type="hidden" {...register('category')} />
              {errors.category && <p className="text-xs text-destructive">{errors.category.message}</p>}
            </div>

            <div className="space-y-2">
              <Label>Оценка</Label>
              <div className="flex gap-1">
                {[1, 2, 3, 4, 5].map((i) => (
                  <button
                    key={i}
                    type="button"
                    onClick={() => {
                      setRating(i);
                      setValue('rating', i, { shouldValidate: true });
                    }}
                    aria-label={`оценка ${i}`}
                  >
                    <Star
                      className={cn(
                        'h-7 w-7 transition-colors',
                        i <= rating ? 'fill-aitu-yellow text-aitu-yellow' : 'text-muted-foreground',
                      )}
                    />
                  </button>
                ))}
              </div>
            </div>

            <div className="space-y-2">
              <Label htmlFor="message">Сообщение</Label>
              <Textarea id="message" rows={5} placeholder="Опиши проблему или пожелание…" {...register('message')} />
              {errors.message && <p className="text-xs text-destructive">{errors.message.message}</p>}
            </div>

            <Button type="submit" disabled={isSubmitting} className="w-full sm:w-auto">
              {isSubmitting ? <Loader2 className="mr-2 h-4 w-4 animate-spin" /> : null}
              Отправить
            </Button>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
