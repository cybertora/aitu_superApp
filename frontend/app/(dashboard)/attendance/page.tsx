'use client';

import { useQuery } from '@tanstack/react-query';
import { ClipboardCheck } from 'lucide-react';
import { PageHeader } from '@/components/layout/page-header';
import { Card, CardContent } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';
import { EmptyState } from '@/components/ui/empty-state';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Badge, type BadgeProps } from '@/components/ui/badge';
import { EduAPI } from '@/lib/api/services';
import { formatDate } from '@/lib/utils';

const statusMap: Record<string, { label: string; variant: BadgeProps['variant'] }> = {
  present: { label: 'присутствовал', variant: 'success' },
  late: { label: 'опоздал', variant: 'warning' },
  absent: { label: 'отсутствовал', variant: 'destructive' },
  excused: { label: 'по причине', variant: 'secondary' },
};

export default function AttendancePage() {
  const { data, isLoading } = useQuery({ queryKey: ['attendance'], queryFn: EduAPI.attendance });

  const total = data?.length ?? 0;
  const present = data?.filter((a) => a.status === 'present').length ?? 0;
  const ratio = total === 0 ? 0 : Math.round((present / total) * 100);

  return (
    <div className="space-y-6">
      <PageHeader title="Посещаемость" description={`Посещено ${present} из ${total} (${ratio}%)`} />

      <Card>
        <CardContent className="pt-6">
          {isLoading ? (
            <Skeleton className="h-64 w-full" />
          ) : !data || data.length === 0 ? (
            <EmptyState icon={ClipboardCheck} title="Нет записей о посещаемости" />
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Дата</TableHead>
                  <TableHead>Предмет</TableHead>
                  <TableHead>Статус</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {data.map((a) => {
                  const s = statusMap[a.status] ?? { label: a.status, variant: 'secondary' as const };
                  return (
                    <TableRow key={a.id}>
                      <TableCell>{formatDate(a.date)}</TableCell>
                      <TableCell className="font-medium">{a.subject}</TableCell>
                      <TableCell>
                        <Badge variant={s.variant}>{s.label}</Badge>
                      </TableCell>
                    </TableRow>
                  );
                })}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
