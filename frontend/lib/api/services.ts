'use client';

import { api } from './client';
import { ENDPOINTS } from './endpoints';
import type {
  AuthPair,
  Booking,
  Course,
  CoworkingSpace,
  DocumentRequest,
  EventItem,
  Exam,
  GPAResponse,
  Grade,
  MarketplaceAd,
  ScheduleItem,
  AttendanceRecord,
  SupportTicket,
  Transaction,
  User,
} from './types';

// ============ AUTH ============
export const AuthAPI = {
  register: (data: { email: string; full_name: string; password: string }) =>
    api.post<{ status: string }>(ENDPOINTS.auth.register, data).then((r) => r.data),

  verifyEmail: (data: { email: string; code: string }) =>
    api.post<{ status: string }>(ENDPOINTS.auth.verifyEmail, data).then((r) => r.data),

  login: (data: { email: string; password: string }) =>
    api.post<AuthPair>(ENDPOINTS.auth.login, data).then((r) => r.data),

  refresh: () => api.post<AuthPair>(ENDPOINTS.auth.refresh, {}).then((r) => r.data),

  logout: () => api.post<{ status: string }>(ENDPOINTS.auth.logout, {}).then((r) => r.data),

  me: () => api.get<User>(ENDPOINTS.auth.me).then((r) => r.data),
};

// ============ EDUCATION ============
export const EduAPI = {
  gpa: () => api.get<GPAResponse>(ENDPOINTS.edu.gpa).then((r) => r.data),
  schedule: () => api.get<ScheduleItem[]>(ENDPOINTS.edu.schedule).then((r) => r.data),
  grades: () => api.get<Grade[]>(ENDPOINTS.edu.grades).then((r) => r.data),
  attendance: () => api.get<AttendanceRecord[]>(ENDPOINTS.edu.attendance).then((r) => r.data),
  submitAttendance: (data: { course_id: string; date: string; status: string }) =>
    api.post(ENDPOINTS.edu.attendance, data).then((r) => r.data),
  courses: () => api.get<Course[]>(ENDPOINTS.edu.courses).then((r) => r.data),
  enroll: (course_id: string) =>
    api.post(ENDPOINTS.edu.enroll, { course_id }).then((r) => r.data),
  examSchedule: () => api.get<Exam[]>(ENDPOINTS.edu.examSchedule).then((r) => r.data),
};

// ============ ADMIN / FINANCE ============
export const AdminAPI = {
  profile: () => api.get<User>(ENDPOINTS.admin.profile).then((r) => r.data),
  updateProfile: (data: { full_name?: string; phone?: string; avatar_url?: string }) =>
    api.put<User>(ENDPOINTS.admin.profile, data).then((r) => r.data),
  payments: () => api.get<Transaction[]>(ENDPOINTS.admin.payments).then((r) => r.data),
  initiatePayment: (data: { amount: number; purpose: string }) =>
    api.post<Transaction>(ENDPOINTS.admin.paymentsInitiate, data).then((r) => r.data),
  documents: () => api.get<DocumentRequest[]>(ENDPOINTS.admin.documents).then((r) => r.data),
  requestDocument: (data: { doc_type: string; purpose: string }) =>
    api.post<DocumentRequest>(ENDPOINTS.admin.documentsRequest, data).then((r) => r.data),
  balance: () => api.get<{ balance: number }>(ENDPOINTS.admin.balance).then((r) => r.data),
  support: () => api.get<SupportTicket[]>(ENDPOINTS.admin.support).then((r) => r.data),
  createSupport: (data: { subject: string; message: string }) =>
    api.post<SupportTicket>(ENDPOINTS.admin.support, data).then((r) => r.data),
};

// ============ COMMUNITY ============
export const CommAPI = {
  events: () => api.get<EventItem[]>(ENDPOINTS.comm.events).then((r) => r.data),
  registerEvent: (id: string) =>
    api.post(ENDPOINTS.comm.eventsRegister(id), {}).then((r) => r.data),
  coworking: () => api.get<CoworkingSpace[]>(ENDPOINTS.comm.coworking).then((r) => r.data),
  myBookings: () =>
    api.get<Booking[]>(`${ENDPOINTS.comm.coworking}/bookings`).then((r) => r.data).catch(() => [] as Booking[]),
  book: (data: { space_id: string; start_at: string; end_at: string }) =>
    api.post<Booking>(ENDPOINTS.comm.coworkingBook, data).then((r) => r.data),
  marketplace: () => api.get<MarketplaceAd[]>(ENDPOINTS.comm.marketplace).then((r) => r.data),
  createAd: (data: { title: string; description: string; price: number; category: string }) =>
    api.post<MarketplaceAd>(ENDPOINTS.comm.marketplaceCreate, data).then((r) => r.data),
  feedback: (data: { category: string; message: string; rating: number }) =>
    api.post(ENDPOINTS.comm.feedback, data).then((r) => r.data),
};
