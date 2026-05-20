'use client';

import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { BookOpenCheck, Loader2 } from 'lucide-react';
import { toast } from 'sonner';
import { PageHeader } from '@/components/layout/page-header';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';
import { EmptyState } from '@/components/ui/empty-state';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { EduAPI } from '@/lib/api/services';
import { extractApiError } from '@/lib/api/client';

export default function CoursesPage() {
  const qc = useQueryClient();
  const [pending, setPending] = useState<string | null>(null);
  const { data, isLoading } = useQuery({ queryKey: ['courses'], queryFn: EduAPI.courses });

  const enroll = useMutation({
    mutationFn: (id: string) => EduAPI.enroll(id),
    onSuccess: () => {
      toast.success('Вы успешно записаны на курс');
      qc.invalidateQueries({ queryKey: ['courses'] });
    },
    onError: (e) => toast.error('Не удалось записаться', { description: extractApiError(e).message }),
    onSettled: () => setPending(null),
  });

  return (
    <div className="space-y-6">
      <PageHeader title="Курсы" description="Запишись на доступные курсы — места ограничены" />

      {isLoading ? (
        <Skeleton className="h-64 w-full" />
      ) : !data || data.length === 0 ? (
        <EmptyState icon={BookOpenCheck} title="Курсов нет" description="В текущем семестре доступных курсов не найдено." />
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {data.map((c) => {
            const free = c.capacity - c.enrolled;
            const full = free <= 0;
            return (
              <Card key={c.id}>
                <CardHeader>
                  <div className="flex items-center justify-between">
                    <Badge variant="outline">{c.code}</Badge>
                    <Badge variant={full ? 'destructive' : 'success'}>
                      {full ? 'мест нет' : `${free} мест`}
                    </Badge>
                  </div>
                  <CardTitle className="mt-2 text-base">{c.title}</CardTitle>
                  <CardDescription>{c.teacher} · {c.credits} ECTS</CardDescription>
                </CardHeader>
                <CardContent>
                  <Button
                    disabled={full || pending === c.id}
                    onClick={() => {
                      setPending(c.id);
                      enroll.mutate(c.id);
                    }}
                    className="w-full"
                  >
                    {pending === c.id ? <Loader2 className="mr-2 h-4 w-4 animate-spin" /> : null}
                    Записаться
                  </Button>
                </CardContent>
              </Card>
            );
          })}
        </div>
      )}
    </div>
  );
}
