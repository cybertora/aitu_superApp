import {
  LayoutDashboard,
  CalendarDays,
  GraduationCap,
  ClipboardCheck,
  BookOpenCheck,
  Wallet,
  FileText,
  PartyPopper,
  Building2,
  ShoppingBag,
  MessageSquare,
  UserCog,
  type LucideIcon,
} from 'lucide-react';

export interface NavItem {
  href: string;
  label: string;
  icon: LucideIcon;
  roles?: Array<'student' | 'teacher' | 'admin'>;
}

export const navItems: NavItem[] = [
  { href: '/dashboard', label: 'Главная', icon: LayoutDashboard },
  { href: '/schedule', label: 'Расписание', icon: CalendarDays },
  { href: '/grades', label: 'Оценки', icon: GraduationCap, roles: ['student', 'admin'] },
  { href: '/attendance', label: 'Посещаемость', icon: ClipboardCheck },
  { href: '/courses', label: 'Курсы', icon: BookOpenCheck },
  { href: '/finance', label: 'Финансы', icon: Wallet },
  { href: '/documents', label: 'Справки', icon: FileText },
  { href: '/events', label: 'События', icon: PartyPopper },
  { href: '/coworking', label: 'Коворкинг', icon: Building2 },
  { href: '/marketplace', label: 'Маркет', icon: ShoppingBag },
  { href: '/feedback', label: 'Обратная связь', icon: MessageSquare },
  { href: '/profile', label: 'Профиль', icon: UserCog },
];
