-- ═══════════════════════════════════════════════════════════════
-- AITU SuperApp — Demo seed data for student 240814@astanait.edu.kz
-- ═══════════════════════════════════════════════════════════════

-- USE THIS STUDENT ID EVERYWHERE: edff78da-6d10-4326-bbd6-b86f4804b43d

-- ───── EDUCATION DB ─────
\c education_db

-- Преподаватели
INSERT INTO teachers (id, full_name, email, department, office_hours) VALUES
  ('11111111-1111-1111-1111-111111111111', 'Айгуль Сериковна Бекова',     'a.bekova@astanait.edu.kz',  'Computer Science',       'Mon-Wed 14:00-16:00, room C1.305'),
  ('22222222-2222-2222-2222-222222222222', 'Данияр Тимурович Касымов',    'd.kassymov@astanait.edu.kz','Mathematics',            'Tue-Thu 10:00-12:00, room C2.210'),
  ('33333333-3333-3333-3333-333333333333', 'Жанар Маратовна Омарова',     'zh.omarova@astanait.edu.kz','Software Engineering',   'Wed-Fri 15:00-17:00, room C1.412'),
  ('44444444-4444-4444-4444-444444444444', 'Ерлан Болатович Сулейменов',  'e.suleimenov@astanait.edu.kz','AI & Data Science',    'Mon-Fri 11:00-12:30, room C3.105')
ON CONFLICT (id) DO NOTHING;

-- Расписание на неделю (Mon=1, Tue=2, ...)
INSERT INTO schedule (id, subject_id, teacher_id, day_of_week, starts_at, ends_at, room) VALUES
  (gen_random_uuid(), '79ee8a7d-797e-498c-8d65-d6f593c6db33', '11111111-1111-1111-1111-111111111111', 1, '09:00', '10:30', 'C1.305'),
  (gen_random_uuid(), 'aab7863d-5597-4ce8-9038-b36bf8a997fd', '22222222-2222-2222-2222-222222222222', 1, '10:45', '12:15', 'C2.210'),
  (gen_random_uuid(), '8569c36f-e370-43d2-bc8b-e96fcfb39542', '33333333-3333-3333-3333-333333333333', 2, '13:00', '14:30', 'C1.412'),
  (gen_random_uuid(), 'b5dbbf21-4504-4c04-9e80-137265d74427', '44444444-4444-4444-4444-444444444444', 2, '14:45', '16:15', 'C3.105'),
  (gen_random_uuid(), '79ee8a7d-797e-498c-8d65-d6f593c6db33', '11111111-1111-1111-1111-111111111111', 3, '09:00', '10:30', 'C1.305'),
  (gen_random_uuid(), '8569c36f-e370-43d2-bc8b-e96fcfb39542', '33333333-3333-3333-3333-333333333333', 4, '11:00', '12:30', 'C1.412'),
  (gen_random_uuid(), 'b5dbbf21-4504-4c04-9e80-137265d74427', '44444444-4444-4444-4444-444444444444', 4, '13:00', '14:30', 'C3.105'),
  (gen_random_uuid(), 'aab7863d-5597-4ce8-9038-b36bf8a997fd', '22222222-2222-2222-2222-222222222222', 5, '10:00', '11:30', 'C2.210');

-- Оценки (GPA ~3.7)
INSERT INTO grades (id, student_id, subject_id, grade, letter) VALUES
  (gen_random_uuid(), 'edff78da-6d10-4326-bbd6-b86f4804b43d', '79ee8a7d-797e-498c-8d65-d6f593c6db33', 92, 'A'),
  (gen_random_uuid(), 'edff78da-6d10-4326-bbd6-b86f4804b43d', 'aab7863d-5597-4ce8-9038-b36bf8a997fd', 87, 'B+'),
  (gen_random_uuid(), 'edff78da-6d10-4326-bbd6-b86f4804b43d', '8569c36f-e370-43d2-bc8b-e96fcfb39542', 95, 'A'),
  (gen_random_uuid(), 'edff78da-6d10-4326-bbd6-b86f4804b43d', 'b5dbbf21-4504-4c04-9e80-137265d74427', 89, 'B+');

-- Курсы (электив-каталог)
INSERT INTO courses (id, code, name, description, capacity, enrolled, credits) VALUES
  (gen_random_uuid(), 'CSE401', 'Cloud Computing',         'AWS, GCP, Azure fundamentals',         30,  18, 3),
  (gen_random_uuid(), 'CSE402', 'Mobile Development',       'iOS & Android with Flutter',           25,  22, 3),
  (gen_random_uuid(), 'AI501',  'Deep Learning',            'Neural networks & PyTorch',            20,  15, 4),
  (gen_random_uuid(), 'SE501',  'DevOps & CI/CD',           'Docker, Kubernetes, GitHub Actions',   25,  12, 3),
  (gen_random_uuid(), 'BIZ301', 'Tech Entrepreneurship',    'How to launch a startup in tech',      40,   8, 2);

-- Экзамены
INSERT INTO exam_schedule (id, subject_id, exam_date, room, type) VALUES
  (gen_random_uuid(), '79ee8a7d-797e-498c-8d65-d6f593c6db33', '2026-06-10 09:00', 'C1.305', 'final'),
  (gen_random_uuid(), 'aab7863d-5597-4ce8-9038-b36bf8a997fd', '2026-06-12 13:00', 'C2.210', 'final'),
  (gen_random_uuid(), '8569c36f-e370-43d2-bc8b-e96fcfb39542', '2026-06-14 10:00', 'C1.412', 'final'),
  (gen_random_uuid(), 'b5dbbf21-4504-4c04-9e80-137265d74427', '2026-06-16 14:00', 'C3.105', 'final');

-- ───── COMMUNITY DB ─────
\c community_db

-- Коворкинги
INSERT INTO coworking_spaces (id, name, capacity, location, description) VALUES
  (gen_random_uuid(), 'Library Hub - Floor 1', 8,  'C1.150', 'Quiet zone with whiteboards'),
  (gen_random_uuid(), 'Startup Lab',           12, 'C2.301', 'Coworking with monitors and dev kits'),
  (gen_random_uuid(), 'Maker Space',           6,  'C3.202', '3D printers, soldering, electronics')
ON CONFLICT DO NOTHING;

-- Новости
INSERT INTO news (id, title, body, published_at, author) VALUES
  (gen_random_uuid(),
   'AITU вошёл в топ-5 IT-вузов Казахстана',
   'По итогам национального рейтинга 2026 года Astana IT University поднялся на 3-е место среди технических вузов страны. Поздравляем студентов и преподавателей!',
   NOW() - INTERVAL '2 days', 'Press Office'),
  (gen_random_uuid(),
   'Открыта регистрация на AITU Hackathon 2026',
   'Главный хакатон года пройдёт 22 мая. Призовой фонд 3 000 000 тенге. Темы: AI, FinTech, Smart City.',
   NOW() - INTERVAL '1 day', 'Student Affairs'),
  (gen_random_uuid(),
   'Расписание сессии опубликовано',
   'Финальные экзамены пройдут с 10 по 20 июня. Полное расписание доступно в разделе Schedule.',
   NOW() - INTERVAL '6 hours', 'Registrar Office'),
  (gen_random_uuid(),
   'Новая стипендиальная программа Google CSE',
   'Студенты CS-направлений могут подать заявку на стипендию $5000 от Google до 1 июня.',
   NOW(), 'Scholarships Dept');

-- Маркетплейс
INSERT INTO marketplace_items (id, seller_id, title, description, price, category, status) VALUES
  (gen_random_uuid(), 'edff78da-6d10-4326-bbd6-b86f4804b43d', 'MacBook Pro 14" M2',        'Состояние идеальное, гарантия до 2027', 800000, 'electronics', 'active'),
  (gen_random_uuid(), 'edff78da-6d10-4326-bbd6-b86f4804b43d', 'Учебник Clean Architecture', 'Robert Martin, на английском',          12000, 'books',       'active'),
  (gen_random_uuid(), 'edff78da-6d10-4326-bbd6-b86f4804b43d', 'Беспроводные наушники Sony',  'WH-1000XM5, в коробке',                 90000, 'electronics', 'active');

-- ───── ADMIN DB ─────
\c admin_db

-- Финансы (баланс студента)
INSERT INTO finance_accounts (id, user_id, balance, currency) VALUES
  (gen_random_uuid(), 'edff78da-6d10-4326-bbd6-b86f4804b43d', 125000, 'KZT')
ON CONFLICT (user_id) DO UPDATE SET balance = 125000;

-- История транзакций
INSERT INTO transactions (id, user_id, amount, type, description, status, created_at) VALUES
  (gen_random_uuid(), 'edff78da-6d10-4326-bbd6-b86f4804b43d',  500000, 'credit', 'Пополнение баланса', 'success', NOW() - INTERVAL '30 days'),
  (gen_random_uuid(), 'edff78da-6d10-4326-bbd6-b86f4804b43d', -250000, 'debit',  'Оплата за обучение Spring 2026', 'success', NOW() - INTERVAL '28 days'),
  (gen_random_uuid(), 'edff78da-6d10-4326-bbd6-b86f4804b43d',  -15000, 'debit',  'Оплата общежития (май)', 'success', NOW() - INTERVAL '5 days'),
  (gen_random_uuid(), 'edff78da-6d10-4326-bbd6-b86f4804b43d',  -10000, 'debit',  'Прачечная (месячный пакет)', 'success', NOW() - INTERVAL '2 days');

SELECT '✅ Seed data loaded for student edff78da-6d10-4326-bbd6-b86f4804b43d' as status;
