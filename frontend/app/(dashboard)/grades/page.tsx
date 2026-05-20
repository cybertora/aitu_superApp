'use client';

import { useQuery } from '@tanstack/react-query';
import { GraduationCap } from 'lucide-react';
import { PageHeader } from '@/components/layout/page-header';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { GpaRing } from '@/components/ui/gpa-ring';
import { Skeleton } from '@/components/ui/skeleton';
import { EmptyState } from '@/components/ui/empty-state';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Badge } from '@/components/ui/badge';
import { EduAPI } from '@/lib/api/services';

export default function GradesPage() {
  const gpa = useQuery({ queryKey: ['gpa'], queryFn: EduAPI.gpa });
  const grades = useQuery({ queryKey: ['grades'], queryFn: EduAPI.grades });

  return (
    <div className="space-y-6">
      <PageHeader title="Оценки" description="GPA рассчитывается по 4-балльной шкале AITU" />

      <div className="grid gap-4 md:grid-cols-3">
        <Card className="md:col-span-1">
          <CardHeader>
            <CardTitle>GPA</CardTitle>
          </CardHeader>
          <CardContent className="flex items-center justify-center">
            {gpa.isLoading ? (
              <Skeleton className="h-36 w-36 rounded-full" />
            ) : (
              <GpaRing value={gpa.data?.gpa_4 ?? 0} size={160} />
            )}
          </CardContent>
        </Card>

        <Card className="md:col-span-2">
          <CardHeader>
            <CardTitle>Ведомость</CardTitle>
          </CardHeader>
          <CardContent>
            {grades.isLoading ? (
              <Skeleton className="h-48 w-full" />
            ) : !grades.data || grades.data.length === 0 ? (
              <EmptyState icon={GraduationCap} title="Оценок ещё нет" />
            ) : (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Предмет</TableHead>
                    <TableHead>Семестр</TableHead>
                    <TableHead>Кредиты</TableHead>
                    <TableHead>Балл</TableHead>
                    <TableHead>Буква</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {grades.data.map((g) => (
                    <TableRow key={g.id}>
                      <TableCell className="font-medium">{g.subject}</TableCell>
                      <TableCell>{g.semester}</TableCell>
                      <TableCell>{g.credits}</TableCell>
                      <TableCell>{g.score}</TableCell>
                      <TableCell>
                        <Badge variant={g.letter.startsWith('A') ? 'success' : g.letter === 'F' ? 'destructive' : 'secondary'}>
                          {g.letter}
                        </Badge>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
