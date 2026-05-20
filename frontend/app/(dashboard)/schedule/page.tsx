'use client';

import { useQuery } from '@tanstack/react-query';
import { CalendarDays } from 'lucide-react';
import { PageHeader } from '@/components/layout/page-header';
import { Card, CardContent } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';
import { EmptyState } from '@/components/ui/empty-state';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Badge } from '@/components/ui/badge';
import { EduAPI } from '@/lib/api/services';
import { formatDateTime } from '@/lib/utils';

export default function SchedulePage() {
  const { data, isLoading } = useQuery({ queryKey: ['schedule'], queryFn: EduAPI.schedule });

  return (
    <div className="space-y-6">
      <PageHeader title="Расписание" description="Твои пары на текущую неделю" />

      <Card>
        <CardContent className="pt-6">
          {isLoading ? (
            <Skeleton className="h-64 w-full" />
          ) : !data || data.length === 0 ? (
            <EmptyState icon={CalendarDays} title="Расписание пустое" description="Пары появятся после регистрации на курсы." />
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Предмет</TableHead>
                  <TableHead>Преподаватель</TableHead>
                  <TableHead>Аудитория</TableHead>
                  <TableHead>Тип</TableHead>
                  <TableHead>Начало</TableHead>
                  <TableHead>Конец</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {data.map((s) => (
                  <TableRow key={s.id}>
                    <TableCell className="font-medium">{s.subject}</TableCell>
                    <TableCell>{s.teacher}</TableCell>
                    <TableCell>{s.room}</TableCell>
                    <TableCell>
                      <Badge variant="secondary">{s.type}</Badge>
                    </TableCell>
                    <TableCell>{formatDateTime(s.starts_at)}</TableCell>
                    <TableCell>{formatDateTime(s.ends_at)}</TableCell>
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
