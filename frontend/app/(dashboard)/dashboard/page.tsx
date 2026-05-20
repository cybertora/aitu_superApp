'use client';

import { useQuery } from '@tanstack/react-query';
import Link from 'next/link';
import { CalendarDays, GraduationCap, Wallet, PartyPopper, ArrowRight } from 'lucide-react';
import { PageHeader } from '@/components/layout/page-header';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { GpaRing } from '@/components/ui/gpa-ring';
import { Skeleton } from '@/components/ui/skeleton';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { AdminAPI, CommAPI, EduAPI } from '@/lib/api/services';
import { useAuthStore } from '@/lib/stores/auth';
import { formatCurrencyKZT, formatDateTime } from '@/lib/utils';

export default function DashboardPage() {
  const { user } = useAuthStore();

  const gpa = useQuery({ queryKey: ['gpa'], queryFn: EduAPI.gpa, retry: 0 });
  const balance = useQuery({ queryKey: ['balance'], queryFn: AdminAPI.balance, retry: 0 });
  const schedule = useQuery({ queryKey: ['schedule'], queryFn: EduAPI.schedule, retry: 0 });
  const events = useQuery({ queryKey: ['events'], queryFn: CommAPI.events, retry: 0 });

  return (
    <div className="space-y-6">
      <PageHeader
        title={`Здравствуй, ${user?.full_name?.split(' ')[0] ?? 'студент'} 👋`}
        description="Сводка по учёбе, финансам и активностям"
      />

      <div className="grid gap-4 md:grid-cols-4">
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Текущий GPA</CardDescription>
          </CardHeader>
          <CardContent className="flex items-center justify-center pb-4">
            {gpa.isLoading ? <Skeleton className="h-32 w-32 rounded-full" /> : <GpaRing value={gpa.data?.gpa_4 ?? 0} />}
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Баланс</CardDescription>
            <CardTitle className="text-3xl text-aitu-blue">
              {balance.isLoading ? <Skeleton className="h-8 w-32" /> : formatCurrencyKZT(balance.data?.balance ?? 0)}
            </CardTitle>
          </CardHeader>
          <CardContent>
            <Button asChild variant="outline" size="sm" className="w-full">
              <Link href="/finance">
                В финансы <ArrowRight className="ml-2 h-4 w-4" />
              </Link>
            </Button>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Заработанных кредитов</CardDescription>
            <CardTitle className="text-3xl text-aitu-blue">
              {gpa.isLoading ? <Skeleton className="h-8 w-16" /> : (gpa.data?.credits ?? 0)}
            </CardTitle>
          </CardHeader>
          <CardContent>
            <Button asChild variant="outline" size="sm" className="w-full">
              <Link href="/grades">
                Открыть оценки <ArrowRight className="ml-2 h-4 w-4" />
              </Link>
            </Button>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Роль</CardDescription>
            <CardTitle className="text-2xl capitalize">
              <Badge variant="warning">{user?.role}</Badge>
            </CardTitle>
          </CardHeader>
          <CardContent>
            <p className="text-sm text-muted-foreground">{user?.email}</p>
          </CardContent>
        </Card>
      </div>

      <div className="grid gap-4 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <CalendarDays className="h-5 w-5 text-aitu-blue" />
              Ближайшие пары
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-2">
            {schedule.isLoading ? (
              <Skeleton className="h-24 w-full" />
            ) : (schedule.data ?? []).slice(0, 4).length === 0 ? (
              <p className="text-sm text-muted-foreground">Пары не найдены</p>
            ) : (
              (schedule.data ?? []).slice(0, 4).map((s) => (
                <div key={s.id} className="flex items-center justify-between rounded-md border p-3">
                  <div>
                    <div className="font-medium">{s.subject}</div>
                    <div className="text-xs text-muted-foreground">
                      {s.teacher} · ауд. {s.room}
                    </div>
                  </div>
                  <div className="text-right text-sm">{formatDateTime(s.starts_at)}</div>
                </div>
              ))
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <PartyPopper className="h-5 w-5 text-aitu-blue" />
              Скоро в кампусе
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-2">
            {events.isLoading ? (
              <Skeleton className="h-24 w-full" />
            ) : (events.data ?? []).slice(0, 4).length === 0 ? (
              <p className="text-sm text-muted-foreground">Событий пока нет</p>
            ) : (
              (events.data ?? []).slice(0, 4).map((e) => (
                <div key={e.id} className="flex items-center justify-between rounded-md border p-3">
                  <div>
                    <div className="font-medium">{e.title}</div>
                    <div className="text-xs text-muted-foreground">{e.location}</div>
                  </div>
                  <div className="text-right text-sm">{formatDateTime(e.starts_at)}</div>
                </div>
              ))
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
