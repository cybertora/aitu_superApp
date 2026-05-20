import { z } from 'zod';

// Mirror of pkg/validator/validator.go — keep regex identical.
export const aituEmailRegex = /^[a-zA-Z0-9._%+-]+@astanait\.edu\.kz$/;

export const aituEmail = z
  .string()
  .min(1, 'Email обязателен')
  .regex(aituEmailRegex, 'Используй корпоративный email @astanait.edu.kz');

// Strong password — must match pkg/validator/validator.go "strong_password":
// >= 8 chars + upper + lower + digit.
export const strongPassword = z
  .string()
  .min(8, 'Минимум 8 символов')
  .refine((v) => /[A-Z]/.test(v), 'Нужна хотя бы одна заглавная буква')
  .refine((v) => /[a-z]/.test(v), 'Нужна хотя бы одна строчная буква')
  .refine((v) => /\d/.test(v), 'Нужна хотя бы одна цифра');

export const verificationCode = z
  .string()
  .regex(/^\d{6}$/, 'Код состоит из 6 цифр');

// --------- Auth schemas ---------
export const loginSchema = z.object({
  email: aituEmail,
  password: z.string().min(1, 'Пароль обязателен'),
});
export type LoginInput = z.infer<typeof loginSchema>;

export const registerSchema = z
  .object({
    email: aituEmail,
    full_name: z.string().min(2, 'Минимум 2 символа').max(100),
    password: strongPassword,
    password_confirm: z.string(),
  })
  .refine((d) => d.password === d.password_confirm, {
    path: ['password_confirm'],
    message: 'Пароли не совпадают',
  });
export type RegisterInput = z.infer<typeof registerSchema>;

export const verifySchema = z.object({
  email: aituEmail,
  code: verificationCode,
});
export type VerifyInput = z.infer<typeof verifySchema>;

// --------- Feature schemas ---------
export const feedbackSchema = z.object({
  category: z.string().min(1, 'Выбери категорию'),
  message: z.string().min(10, 'Минимум 10 символов').max(2000),
  rating: z.number().min(1).max(5),
});
export type FeedbackInput = z.infer<typeof feedbackSchema>;

export const documentRequestSchema = z.object({
  doc_type: z.string().min(1, 'Выбери тип справки'),
  purpose: z.string().min(3, 'Опиши цель').max(500),
});
export type DocumentRequestInput = z.infer<typeof documentRequestSchema>;

export const paymentInitiateSchema = z.object({
  amount: z.coerce.number().int().positive('Сумма должна быть положительной'),
  purpose: z.string().min(2).max(200),
});
export type PaymentInitiateInput = z.infer<typeof paymentInitiateSchema>;

export const coworkingBookSchema = z.object({
  space_id: z.string().min(1),
  start_at: z.string().min(1, 'Укажи начало'),
  end_at: z.string().min(1, 'Укажи конец'),
});
export type CoworkingBookInput = z.infer<typeof coworkingBookSchema>;

export const marketplaceAdSchema = z.object({
  title: z.string().min(3).max(120),
  description: z.string().min(10).max(2000),
  price: z.coerce.number().int().min(0),
  category: z.string().min(1),
});
export type MarketplaceAdInput = z.infer<typeof marketplaceAdSchema>;

export const profileUpdateSchema = z.object({
  full_name: z.string().min(2).max(100),
  phone: z.string().optional().or(z.literal('')),
  avatar_url: z.string().url().optional().or(z.literal('')),
});
export type ProfileUpdateInput = z.infer<typeof profileUpdateSchema>;
