# AITU SuperApp — Frontend

Next.js 14 + TypeScript + Tailwind + shadcn-style UI для AITU SuperApp.

## Стек

- **Next.js 14** App Router + standalone output (для Docker)
- **TypeScript** strict
- **Tailwind CSS** + AITU palette (`#003DA5` blue, `#FFD100` yellow)
- **shadcn/ui-style** компоненты на Radix UI primitives
- **Zustand** (auth store, persisted) + **TanStack Query** (data fetching)
- **react-hook-form** + **zod** (валидация форм)
- **axios** с авто-refresh access token на 401
- **next-themes** (dark mode)
- **sonner** (toasts), **lucide-react** (icons)

## Структура

```
frontend/
├── app/                        # Next.js App Router
│   ├── (auth)/                 # login / register / verify
│   ├── (dashboard)/            # 12 защищённых страниц
│   ├── globals.css             # AITU palette + dark mode
│   ├── layout.tsx              # ThemeProvider + QueryClient + Toaster
│   └── page.tsx                # Landing
├── components/
│   ├── layout/                 # sidebar, topbar, theme-toggle, page-header
│   └── ui/                     # 14 shadcn-style компонентов
├── lib/
│   ├── api/                    # client, endpoints, services, types
│   ├── hooks/use-auth.ts
│   ├── stores/auth.ts          # Zustand persist
│   ├── providers.tsx
│   ├── utils.ts                # cn, formatCurrencyKZT, formatDate
│   └── validators.ts           # zod schemas (mirror pkg/validator)
└── middleware.ts               # cookie-based route guard
```

## Эндпоинты

`lib/api/endpoints.ts` повторяет **точно** `gateway/internal/router/router.go`:

- `POST /api/v1/auth/{register, verify-email, login, refresh, logout}` · `GET /api/v1/auth/me`
- `GET /api/v1/edu/{gpa, schedule, grades, attendance, courses, exams}` · `POST /api/v1/edu/{attendance, courses/enroll}`
- `GET/PUT /api/v1/admin/profile` · `POST /api/v1/admin/{payments/initiate, documents/request}` · `GET /api/v1/admin/{payments, documents, balance, support}`
- `GET /api/v1/comm/{events, coworking, marketplace}` · `POST /api/v1/comm/{events/:id/register, coworking/book, marketplace, feedback}`

## Запуск локально

```bash
cp .env.local.example .env.local
npm install
npm run dev
```

В Docker — через корневой `docker-compose.yml`, сервис `frontend` слушает `:3000`.

## Безопасность

- **Access token** хранится в `localStorage` + in-memory (короткий TTL 15 мин)
- **Refresh token** — httpOnly cookie `refresh_token` на пути `/api/v1/auth` (выставляет gateway)
- На 401 axios interceptor дёргает `POST /api/v1/auth/refresh` (использует cookie) и повторяет запрос
- `middleware.ts` смотрит на наличие cookie — закрытые маршруты блокируются до login

## Связь с backend

- Валидаторы в `lib/validators.ts` повторяют `pkg/validator/validator.go`:
  - `aitu_email` regex: `^[a-zA-Z0-9._%+-]+@astanait\.edu\.kz$`
  - `strong_password`: ≥8, заглавная + строчная + цифра
- Сетевые ошибки — нормализуются `extractApiError` → `{ message, code, status }`

## Темы

Поддержка светлой/тёмной/системной темы через `next-themes`. Переключатель в правом верхнем углу.
