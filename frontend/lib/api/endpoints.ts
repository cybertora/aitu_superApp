// Mirrors gateway/internal/router/router.go exactly.
// Any change here MUST be reflected in the backend router.

export const ENDPOINTS = {
  auth: {
    register: '/api/v1/auth/register',
    verifyEmail: '/api/v1/auth/verify-email',
    login: '/api/v1/auth/login',
    refresh: '/api/v1/auth/refresh',
    logout: '/api/v1/auth/logout',
    me: '/api/v1/auth/me',
  },
  edu: {
    gpa: '/api/v1/edu/gpa',
    attendance: '/api/v1/edu/attendance',
    enroll: '/api/v1/edu/courses/enroll',
    examSchedule: '/api/v1/edu/exams',
    schedule: '/api/v1/edu/schedule',
    grades: '/api/v1/edu/grades',
    courses: '/api/v1/edu/courses',
  },
  admin: {
    profile: '/api/v1/admin/profile',
    payments: '/api/v1/admin/payments',
    paymentsInitiate: '/api/v1/admin/payments/initiate',
    documents: '/api/v1/admin/documents',
    documentsRequest: '/api/v1/admin/documents/request',
    balance: '/api/v1/admin/balance',
    support: '/api/v1/admin/support',
  },
  comm: {
    events: '/api/v1/comm/events',
    eventsRegister: (id: string | number) => `/api/v1/comm/events/${id}/register`,
    coworking: '/api/v1/comm/coworking',
    coworkingBook: '/api/v1/comm/coworking/book',
    marketplace: '/api/v1/comm/marketplace',
    marketplaceCreate: '/api/v1/comm/marketplace',
    feedback: '/api/v1/comm/feedback',
  },
} as const;
