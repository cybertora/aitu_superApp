import Link from 'next/link';
import { Button } from '@/components/ui/button';
import { GraduationCap, Wallet, Users, ShieldCheck } from 'lucide-react';

export default function Landing() {
  return (
    <div className="min-h-screen bg-gradient-to-br from-aitu-blue via-aitu-blue-dark to-aitu-blue-light text-white">
      <header className="container flex items-center justify-between py-6">
        <div className="flex items-center gap-3">
          <div className="flex h-10 w-10 items-center justify-center rounded-md bg-aitu-yellow text-aitu-blue-dark font-bold">
            A
          </div>
          <span className="text-lg font-bold">AITU SuperApp</span>
        </div>
        <div className="flex gap-2">
          <Button asChild variant="ghost" className="text-white hover:bg-white/10">
            <Link href="/login">Войти</Link>
          </Button>
          <Button asChild variant="accent">
            <Link href="/register">Регистрация</Link>
          </Button>
        </div>
      </header>

      <main className="container py-16">
        <section className="mx-auto max-w-3xl text-center">
          <h1 className="text-4xl font-extrabold tracking-tight sm:text-5xl">
            Единая экосистема <span className="text-aitu-yellow">Astana IT University</span>
          </h1>
          <p className="mt-5 text-lg text-white/85">
            Расписание, оценки, финансы, справки, события, коворкинг и маркетплейс — всё в одном
            приложении. Только для @astanait.edu.kz.
          </p>
          <div className="mt-8 flex flex-wrap justify-center gap-3">
            <Button asChild size="lg" variant="accent">
              <Link href="/register">Начать</Link>
            </Button>
            <Button asChild size="lg" variant="outline" className="border-white/40 bg-transparent text-white hover:bg-white/10">
              <Link href="/login">У меня уже есть аккаунт</Link>
            </Button>
          </div>
        </section>

        <section className="mt-20 grid gap-6 sm:grid-cols-2 lg:grid-cols-4">
          <FeatureCard icon={GraduationCap} title="Учёба" text="Расписание, GPA, посещаемость и курсы" />
          <FeatureCard icon={Wallet} title="Финансы" text="Оплата обучения и справки" />
          <FeatureCard icon={Users} title="Сообщество" text="События, коворкинг, маркетплейс" />
          <FeatureCard icon={ShieldCheck} title="Безопасно" text="JWT + email-верификация" />
        </section>
      </main>

      <footer className="container py-8 text-center text-sm text-white/70">
        © {new Date().getFullYear()} Astana IT University · AITU SuperApp
      </footer>
    </div>
  );
}

function FeatureCard({
  icon: Icon,
  title,
  text,
}: {
  icon: React.ComponentType<{ className?: string }>;
  title: string;
  text: string;
}) {
  return (
    <div className="rounded-xl border border-white/15 bg-white/10 p-5 backdrop-blur">
      <Icon className="h-7 w-7 text-aitu-yellow" />
      <h3 className="mt-3 font-semibold">{title}</h3>
      <p className="mt-1 text-sm text-white/80">{text}</p>
    </div>
  );
}
