'use client';

import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { PartyPopper, MapPin, Users, Loader2 } from 'lucide-react';
import { PageHeader } from '@/components/layout/page-header';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';
import { EmptyState } from '@/components/ui/empty-state';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { CommAPI } from '@/lib/api/services';
import { extractApiError } from '@/lib/api/client';
import { formatDateTime } from '@/lib/utils';

export default function EventsPage() {
  const qc = useQueryClient();
  const [pending, setPending] = useState<string | null>(null);
  const { data, isLoading } = useQuery({ queryKey: ['events'], queryFn: CommAPI.events });

  const reg = useMutation({
    mutationFn: (id: string) => CommAPI.registerEvent(id),
    onSuccess: () => {
      toast.success('Вы зарегистрированы на событие');
      qc.invalidateQueries({ queryKey: ['events'] });
    },
    onError: (e) => toast.error('Не удалось', { description: extractApiError(e).message }),
    onSettled: () => setPending(null),
  });

  return (
    <div className="space-y-6">
      <PageHeader title="События" description="Кампус-движ — митапы, хакатоны, лекции" />

      {isLoading ? (
        <Skeleton className="h-64 w-full" />
      ) : !data || data.length === 0 ? (
        <EmptyState icon={PartyPopper} title="Событий пока нет" />
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {data.map((e) => {
            const free = e.capacity - e.registered;
            const full = free <= 0;
            return (
              <Card key={e.id}>
                <CardHeader>
                  <div className="flex items-center justify-between">
                    <Badge variant="default">{formatDateTime(e.starts_at)}</Badge>
                    <Badge variant={full ? 'destructive' : 'success'}>
                      {full ? 'мест нет' : `${free} мест`}
                    </Badge>
                  </div>
                  <CardTitle className="mt-2 text-base">{e.title}</CardTitle>
                  <CardDescription className="line-clamp-2">{e.description}</CardDescription>
                </CardHeader>
                <CardContent className="space-y-3">
                  <div className="flex items-center gap-3 text-sm text-muted-foreground">
                    <span className="flex items-center gap-1">
                      <MapPin className="h-3.5 w-3.5" /> {e.location}
                    </span>
                    <span className="flex items-center gap-1">
                      <Users className="h-3.5 w-3.5" /> {e.registered}/{e.capacity}
                    </span>
                  </div>
                  <Button
                    disabled={full || pending === e.id}
                    onClick={() => {
                      setPending(e.id);
                      reg.mutate(e.id);
                    }}
                    className="w-full"
                  >
                    {pending === e.id ? <Loader2 className="mr-2 h-4 w-4 animate-spin" /> : null}
                    Зарегистрироваться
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
