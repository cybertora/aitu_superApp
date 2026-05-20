package handler

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/aitu-superapp/aitu-superapp/pkg/httperr"
	"github.com/aitu-superapp/aitu-superapp/pkg/middleware"
)

// Эти алиасы возвращают ГОЛЫЙ массив (без обёртки {items: [...]}),
// потому что фронт ждёт именно массив и вызывает .map() напрямую.

// ---------- EDUCATION ----------

func (h *EduHandler) ScheduleArray(c *fiber.Ctx) error {
	rows, err := eduPool.Query(c.UserContext(), `
		SELECT sc.id, s.code, s.name, COALESCE(t.full_name,''), sc.day_of_week, sc.starts_at, sc.ends_at, sc.room
		FROM schedule sc
		JOIN subjects s ON s.id = sc.subject_id
		LEFT JOIN teachers t ON t.id = sc.teacher_id
		ORDER BY sc.day_of_week, sc.starts_at`)
	if err != nil {
		return httperr.Internal(err.Error())
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var id, code, name, teacher, room string
		var day int16
		var starts, ends pgtype.Time
		if err := rows.Scan(&id, &code, &name, &teacher, &day, &starts, &ends, &room); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "subject_code": code, "subject_name": name,
			"teacher": teacher, "day_of_week": day,
			"starts_at": formatTime(starts), "ends_at": formatTime(ends),
			"room": room,
		})
	}
	return c.JSON(items)
}

func (h *EduHandler) GradesArray(c *fiber.Ctx) error {
	uid, _ := c.Locals(middleware.CtxUserIDKey).(string)
	rows, err := eduPool.Query(c.UserContext(), `
		SELECT g.id, s.code, s.name, g.score, g.created_at
		FROM grades g
		JOIN subjects s ON s.id = g.subject_id
		WHERE g.student_id = $1
		ORDER BY g.created_at DESC`, uid)
	if err != nil {
		return httperr.Internal(err.Error())
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var id, code, name string
		var score float64
		var at time.Time
		if err := rows.Scan(&id, &code, &name, &score, &at); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "subject_code": code, "subject_name": name,
			"score": score, "created_at": at,
		})
	}
	return c.JSON(items)
}

func (h *EduHandler) AttendanceArray(c *fiber.Ctx) error {
	uid, _ := c.Locals(middleware.CtxUserIDKey).(string)
	rows, err := eduPool.Query(c.UserContext(), `
		SELECT a.id, s.code, s.name, a.status, a.created_at
		FROM attendance a
		JOIN schedule sc ON sc.id = a.schedule_id
		JOIN subjects s ON s.id = sc.subject_id
		WHERE a.student_id = $1
		ORDER BY a.created_at DESC LIMIT 100`, uid)
	if err != nil {
		return httperr.Internal(err.Error())
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var id, code, name, status string
		var at time.Time
		if err := rows.Scan(&id, &code, &name, &status, &at); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "subject_code": code, "subject_name": name,
			"status": status, "date": at,
		})
	}
	return c.JSON(items)
}

func (h *EduHandler) CoursesArray(c *fiber.Ctx) error {
	rows, err := eduPool.Query(c.UserContext(), `
		SELECT c.id, s.code, s.name, s.credits, c.semester, c.capacity, c.enrolled
		FROM courses c JOIN subjects s ON s.id = c.subject_id ORDER BY s.code`)
	if err != nil {
		return httperr.Internal(err.Error())
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var id, code, name, sem string
		var credits, capa, enr int
		if err := rows.Scan(&id, &code, &name, &credits, &sem, &capa, &enr); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "code": code, "name": name, "credits": credits,
			"semester": sem, "capacity": capa, "enrolled": enr,
			"seats_left": capa - enr,
		})
	}
	return c.JSON(items)
}

func (h *EduHandler) ExamsArray(c *fiber.Ctx) error {
	rows, err := eduPool.Query(c.UserContext(), `
		SELECT e.id, s.code, s.name, e.exam_at, e.room, e.examiner
		FROM exam_schedule e JOIN subjects s ON s.id = e.subject_id ORDER BY e.exam_at`)
	if err != nil {
		return httperr.Internal(err.Error())
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var id, code, name, room, examiner string
		var at time.Time
		if err := rows.Scan(&id, &code, &name, &at, &room, &examiner); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "subject_code": code, "subject_name": name,
			"exam_at": at, "room": room, "examiner": examiner,
		})
	}
	return c.JSON(items)
}

func (h *EduHandler) TeachersArray(c *fiber.Ctx) error {
	q := "%" + c.Query("q") + "%"
	rows, err := eduPool.Query(c.UserContext(), `
		SELECT id, full_name, email, department, office_hours
		FROM teachers
		WHERE full_name ILIKE $1 OR email ILIKE $1 OR department ILIKE $1
		ORDER BY full_name`, q)
	if err != nil {
		return httperr.Internal(err.Error())
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var id, name, email, dept, hours string
		if err := rows.Scan(&id, &name, &email, &dept, &hours); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "full_name": name, "email": email,
			"department": dept, "office_hours": hours,
		})
	}
	return c.JSON(items)
}

// ---------- ADMIN ----------

func (h *AdminHandler) FinanceArray(c *fiber.Ctx) error {
	uid, _ := c.Locals(middleware.CtxUserIDKey).(string)
	rows, err := admPool.Query(c.UserContext(), `
		SELECT id, amount, purpose, status, created_at
		FROM transactions WHERE user_id = $1 ORDER BY created_at DESC LIMIT 50`, uid)
	if err != nil {
		return httperr.Internal(err.Error())
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var id, purpose, status string
		var amount int64
		var at time.Time
		if err := rows.Scan(&id, &amount, &purpose, &status, &at); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "amount": amount, "purpose": purpose,
			"status": status, "created_at": at,
		})
	}
	return c.JSON(items)
}

func (h *AdminHandler) DocsArray(c *fiber.Ctx) error {
	return c.JSON([]fiber.Map{
		{"id": "doc-1", "type": "Transcript", "status": "ready", "created_at": time.Now().Add(-72 * time.Hour)},
		{"id": "doc-2", "type": "Enrollment Letter", "status": "pending", "created_at": time.Now().Add(-24 * time.Hour)},
		{"id": "doc-3", "type": "Recommendation", "status": "ready", "created_at": time.Now().Add(-12 * time.Hour)},
	})
}

// ---------- COMMUNITY ----------

func (h *CommHandler) EventsArray(c *fiber.Ctx) error {
	rows, err := commPool.Query(c.UserContext(), `
		SELECT id, title, description, starts_at, capacity, registered, is_paid FROM events ORDER BY starts_at`)
	if err != nil {
		return httperr.Internal(err.Error())
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var id, title, desc string
		var starts time.Time
		var capa, reg int
		var paid bool
		if err := rows.Scan(&id, &title, &desc, &starts, &capa, &reg, &paid); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "title": title, "description": desc,
			"starts_at": starts, "capacity": capa, "registered": reg,
			"is_paid": paid, "seats_left": capa - reg,
		})
	}
	return c.JSON(items)
}

func (h *CommHandler) CoworkingArray(c *fiber.Ctx) error {
	rows, err := commPool.Query(c.UserContext(), `
		SELECT id, name, floor, seats FROM coworking_spaces ORDER BY floor, name`)
	if err != nil {
		return httperr.Internal(err.Error())
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var id, name string
		var floor, seats int
		if err := rows.Scan(&id, &name, &floor, &seats); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "name": name, "floor": floor, "seats": seats,
		})
	}
	return c.JSON(items)
}

func (h *CommHandler) MarketplaceArray(c *fiber.Ctx) error {
	rows, err := commPool.Query(c.UserContext(), `
		SELECT id, seller_id, title, COALESCE(description,''), price, status, created_at
		FROM marketplace_items ORDER BY created_at DESC LIMIT 100`)
	if err != nil {
		return httperr.Internal(err.Error())
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var id, seller, title, desc, status string
		var price int64
		var at time.Time
		if err := rows.Scan(&id, &seller, &title, &desc, &price, &status, &at); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "seller_id": seller, "title": title,
			"description": desc, "price": price,
			"status": status, "created_at": at,
		})
	}
	return c.JSON(items)
}

func (h *CommHandler) NewsArray(c *fiber.Ctx) error {
	rows, err := commPool.Query(c.UserContext(), `
		SELECT id, title, body, published_at FROM news ORDER BY published_at DESC LIMIT 20`)
	if err != nil {
		return httperr.Internal(err.Error())
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var id, title, body string
		var at time.Time
		if err := rows.Scan(&id, &title, &body, &at); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "title": title, "body": body, "published_at": at,
		})
	}
	return c.JSON(items)
}

func (h *CommHandler) LostFoundArray(c *fiber.Ctx) error {
	rows, err := commPool.Query(c.UserContext(), `
		SELECT id, user_id, kind, title, COALESCE(description,''), created_at
		FROM lost_found_items ORDER BY created_at DESC LIMIT 100`)
	if err != nil {
		return httperr.Internal(err.Error())
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var id, uid, kind, title, desc string
		var at time.Time
		if err := rows.Scan(&id, &uid, &kind, &title, &desc, &at); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "user_id": uid, "kind": kind,
			"title": title, "description": desc, "created_at": at,
		})
	}
	return c.JSON(items)
}
