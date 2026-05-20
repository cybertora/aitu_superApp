// Shared API types — kept loose where backend uses dynamic JSON.

export interface User {
  id: string;
  email: string;
  full_name: string;
  role: 'student' | 'teacher' | 'admin';
  status?: string;
  phone?: string;
  avatar_url?: string;
  created_at?: string;
}

export interface AuthPair {
  access_token: string;
  refresh_token?: string;
  user: User;
}

export interface ApiError {
  code: string;
  message: string;
  status?: number;
}

export interface Pagination {
  page: number;
  page_size: number;
  total?: number;
}

// Education
export interface GPAResponse {
  student_id: string;
  gpa_4: number;
  credits: number;
}

export interface ScheduleItem {
  id: string;
  subject: string;
  teacher: string;
  room: string;
  starts_at: string;
  ends_at: string;
  type: string;
}

export interface Grade {
  id: string;
  subject: string;
  score: number;
  letter: string;
  semester: string;
  credits: number;
}

export interface AttendanceRecord {
  id: string;
  subject: string;
  date: string;
  status: 'present' | 'absent' | 'late' | 'excused';
}

export interface Course {
  id: string;
  code: string;
  title: string;
  credits: number;
  capacity: number;
  enrolled: number;
  teacher: string;
}

export interface Exam {
  id: string;
  subject: string;
  starts_at: string;
  room: string;
  type: string;
}

// Admin / Finance
export interface Transaction {
  id: string;
  amount: number;
  status: 'pending' | 'success' | 'failed';
  purpose: string;
  created_at: string;
}

export interface DocumentRequest {
  id: string;
  doc_type: string;
  purpose: string;
  status: 'pending' | 'in_progress' | 'ready' | 'rejected';
  created_at: string;
  ready_at?: string;
}

export interface SupportTicket {
  id: string;
  subject: string;
  status: string;
  created_at: string;
}

// Community
export interface EventItem {
  id: string;
  title: string;
  description: string;
  starts_at: string;
  location: string;
  capacity: number;
  registered: number;
}

export interface CoworkingSpace {
  id: string;
  name: string;
  capacity: number;
  amenities?: string[];
}

export interface Booking {
  id: string;
  space_id: string;
  start_at: string;
  end_at: string;
  status: string;
}

export interface MarketplaceAd {
  id: string;
  title: string;
  description: string;
  price: number;
  category: string;
  author: string;
  created_at: string;
}
