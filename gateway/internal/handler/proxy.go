// Package handler — domain proxy handlers (education, admin, community).
package handler

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aitu-superapp/aitu-superapp/pkg/httperr"
	"github.com/aitu-superapp/aitu-superapp/pkg/middleware"

	adminv1 "github.com/aitu-superapp/aitu-superapp/proto/gen/admin/v1"
	communityv1 "github.com/aitu-superapp/aitu-superapp/proto/gen/community/v1"
	educationv1 "github.com/aitu-superapp/aitu-superapp/proto/gen/education/v1"

	"github.com/aitu-superapp/aitu-superapp/gateway/internal/client"
)

// ───────────────────────────────────────────────────────────────────────────
// Direct DB pools (BFF read-side). Initialized once at startup.
// ───────────────────────────────────────────────────────────────────────────

var (
	eduPool  *pgxpool.Pool
	admPool  *pgxpool.Pool
	commPool *pgxpool.Pool
)

func InitDBPools(ctx context.Context) error {
	var err error
	if eduPool, err = pgxpool.New(ctx, os.Getenv("EDUCATION_DB_DSN")); err != nil {
		return fmt.Errorf("edu pool: %w", err)
	}
	if err := eduPool.Ping(ctx); err != nil {
		return fmt.Errorf("edu ping: %w", err)
	}
	if admPool, err = pgxpool.New(ctx, os.Getenv("ADMIN_DB_DSN")); err != nil {
		return fmt.Errorf("adm pool: %w", err)
	}
	if err := admPool.Ping(ctx); err != nil {
		return fmt.Errorf("adm ping: %w", err)
	}
	if commPool, err = pgxpool.New(ctx, os.Getenv("COMMUNITY_DB_DSN")); err != nil {
		return fmt.Errorf("comm pool: %w", err)
	}
	if err := commPool.Ping(ctx); err != nil {
		return fmt.Errorf("comm ping: %w", err)
	}
	return nil
}

func CloseDBPools() {
	if eduPool != nil {
		eduPool.Close()
	}
	if admPool != nil {
		admPool.Close()
	}
	if commPool != nil {
		commPool.Close()
	}
}

// formatTime converts pgtype.Time (microseconds since midnight) to "HH:MM"
func formatTime(t pgtype.Time) string {
	if !t.Valid {
		return ""
	}
	totalSec := t.Microseconds / 1_000_000
	h := totalSec / 3600
	m := (totalSec % 3600) / 60
	return fmt.Sprintf("%02d:%02d", h, m)
}

// ═══════════════════════════════════════════════════════════════════════════
// EDUCATION HANDLER
// ═══════════════════════════════════════════════════════════════════════════

type EduHandler struct{ c *client.Clients }

func NewEdu(c *client.Clients) *EduHandler { return &EduHandler{c: c} }

func (h *EduHandler) GPA(c *fiber.Ctx) error {
	uid, _ := c.Locals(middleware.CtxUserIDKey).(string)
	res, err := h.c.Edu.GetStudentGPA(c.UserContext(), &educationv1.GetStudentGPARequest{StudentID: uid})
	if err != nil {
		return httperr.Internal(err.Error())
	}
	return c.JSON(res)
}

func (h *EduHandler) ExamSchedule(c *fiber.Ctx) error {
	rows, err := eduPool.Query(c.UserContext(), `
		SELECT e.id, s.code, s.name, e.exam_at, e.room, e.examiner
		FROM exam_schedule e
		JOIN subjects s ON s.id = e.subject_id
		ORDER BY e.exam_at`)
	if err != nil {
		return httperr.Internal(err.Error())
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var id, code, name, room, examiner string
		var at time.Time
		if err := rows.Scan(&id, &code, &name, &at, &room, &examiner); err != nil {
			fmt.Println("ExamSchedule scan err:", err)
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "subject_code": code, "subject_name": name,
			"exam_at": at, "room": room, "examiner": examiner,
		})
	}
	return c.JSON(fiber.Map{"items": items})
}

func (h *EduHandler) Enroll(c *fiber.Ctx) error {
	uid, _ := c.Locals(middleware.CtxUserIDKey).(string)
	var body struct {
		CourseID string `json:"course_id"`
	}
	if err := c.BodyParser(&body); err != nil {
		return httperr.BadRequest("invalid JSON")
	}
	res, err := h.c.Edu.EnrollToCourse(c.UserContext(), &educationv1.EnrollToCourseRequest{
		StudentID: uid, CourseID: body.CourseID,
	})
	if err != nil {
		return httperr.BadRequest(err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(res)
}

func (h *EduHandler) MarkAttendance(c *fiber.Ctx) error {
	uid, _ := c.Locals(middleware.CtxUserIDKey).(string)
	var body struct {
		ScheduleID string `json:"schedule_id"`
		Status     string `json:"status"`
	}
	if err := c.BodyParser(&body); err != nil {
		return httperr.BadRequest("invalid JSON")
	}
	res, err := h.c.Edu.SubmitAttendance(c.UserContext(), &educationv1.SubmitAttendanceRequest{
		StudentID: uid, ScheduleID: body.ScheduleID, Status: parseAttendanceStatus(body.Status),
	})
	if err != nil {
		return httperr.Internal(err.Error())
	}
	return c.JSON(res)
}

func parseAttendanceStatus(s string) educationv1.AttendanceStatus {
	switch s {
	case "ABSENT":
		return educationv1.AttendanceStatusAbsent
	case "LATE":
		return educationv1.AttendanceStatusLate
	case "EXCUSED":
		return educationv1.AttendanceStatusExcused
	default:
		return educationv1.AttendanceStatusPresent
	}
}

func (h *EduHandler) Grades(c *fiber.Ctx) error { return h.GPA(c) }

func (h *EduHandler) ScheduleToday(c *fiber.Ctx) error {
	dow := int(time.Now().Weekday())
	if dow == 0 {
		dow = 7
	}
	return h.scheduleQuery(c, `
		SELECT sc.id, s.code, s.name, COALESCE(t.full_name,''), sc.day_of_week, sc.starts_at, sc.ends_at, sc.room
		FROM schedule sc
		JOIN subjects s ON s.id = sc.subject_id
		LEFT JOIN teachers t ON t.id = sc.teacher_id
		WHERE sc.day_of_week = $1
		ORDER BY sc.starts_at`, dow)
}

func (h *EduHandler) ScheduleWeek(c *fiber.Ctx) error {
	return h.scheduleQuery(c, `
		SELECT sc.id, s.code, s.name, COALESCE(t.full_name,''), sc.day_of_week, sc.starts_at, sc.ends_at, sc.room
		FROM schedule sc
		JOIN subjects s ON s.id = sc.subject_id
		LEFT JOIN teachers t ON t.id = sc.teacher_id
		ORDER BY sc.day_of_week, sc.starts_at`)
}

func (h *EduHandler) scheduleQuery(c *fiber.Ctx, query string, args ...interface{}) error {
	rows, err := eduPool.Query(c.UserContext(), query, args...)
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
			fmt.Println("schedule scan err:", err)
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "subject_code": code, "subject_name": name,
			"teacher": teacher, "day_of_week": day,
			"starts_at": formatTime(starts), "ends_at": formatTime(ends),
			"room": room,
		})
	}
	if err := rows.Err(); err != nil {
		fmt.Println("schedule rows.Err:", err)
	}
	return c.JSON(fiber.Map{"items": items})
}

func (h *EduHandler) AttendanceHistory(c *fiber.Ctx) error {
	uid, _ := c.Locals(middleware.CtxUserIDKey).(string)
	rows, err := eduPool.Query(c.UserContext(), `
		SELECT a.id, s.code, s.name, a.status, a.created_at
		FROM attendance a
		JOIN schedule sc ON sc.id = a.schedule_id
		JOIN subjects s ON s.id = sc.subject_id
		WHERE a.student_id = $1
		ORDER BY a.created_at DESC
		LIMIT 100`, uid)
	if err != nil {
		return httperr.Internal(err.Error())
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var id, code, name, status string
		var at time.Time
		if err := rows.Scan(&id, &code, &name, &status, &at); err != nil {
			fmt.Println("attendance scan err:", err)
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "subject_code": code, "subject_name": name,
			"status": status, "date": at,
		})
	}
	return c.JSON(fiber.Map{"items": items})
}

func (h *EduHandler) Catalog(c *fiber.Ctx) error {
	rows, err := eduPool.Query(c.UserContext(), `
		SELECT c.id, s.code, s.name, s.credits, c.semester, c.capacity, c.enrolled
		FROM courses c
		JOIN subjects s ON s.id = c.subject_id
		ORDER BY s.code`)
	if err != nil {
		return httperr.Internal(err.Error())
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var id, code, name, sem string
		var credits, capa, enr int
		if err := rows.Scan(&id, &code, &name, &credits, &sem, &capa, &enr); err != nil {
			fmt.Println("catalog scan err:", err)
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "code": code, "name": name, "credits": credits,
			"semester": sem, "capacity": capa, "enrolled": enr,
			"seats_left": capa - enr,
		})
	}
	return c.JSON(fiber.Map{"items": items})
}

func (h *EduHandler) DropCourse(c *fiber.Ctx) error {
	uid, _ := c.Locals(middleware.CtxUserIDKey).(string)
	courseID := c.Query("course_id")
	if courseID == "" {
		return httperr.BadRequest("course_id required")
	}
	tag, err := eduPool.Exec(c.UserContext(),
		`DELETE FROM course_enrollments WHERE student_id=$1 AND course_id=$2`, uid, courseID)
	if err != nil {
		return httperr.Internal(err.Error())
	}
	return c.JSON(fiber.Map{"ok": true, "deleted": tag.RowsAffected()})
}

func (h *EduHandler) TeacherSearch(c *fiber.Ctx) error {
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
			fmt.Println("teachers scan err:", err)
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "full_name": name, "email": email,
			"department": dept, "office_hours": hours,
		})
	}
	return c.JSON(fiber.Map{"items": items})
}

func (h *EduHandler) OfficeHours(c *fiber.Ctx) error {
	rows, err := eduPool.Query(c.UserContext(), `
		SELECT id, full_name, department, office_hours
		FROM teachers
		WHERE office_hours <> ''
		ORDER BY full_name`)
	if err != nil {
		return httperr.Internal(err.Error())
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var id, name, dept, hours string
		if err := rows.Scan(&id, &name, &dept, &hours); err != nil {
			fmt.Println("office-hours scan err:", err)
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "full_name": name,
			"department": dept, "office_hours": hours,
		})
	}
	return c.JSON(fiber.Map{"items": items})
}

// ═══════════════════════════════════════════════════════════════════════════
// ADMIN HANDLER
// ═══════════════════════════════════════════════════════════════════════════

type AdminHandler struct{ c *client.Clients }

func NewAdmin(c *client.Clients) *AdminHandler { return &AdminHandler{c: c} }

func (h *AdminHandler) Balance(c *fiber.Ctx) error {
	uid, _ := c.Locals(middleware.CtxUserIDKey).(string)
	res, err := h.c.Admin.GetAccountBalance(c.UserContext(), &adminv1.GetAccountBalanceRequest{UserID: uid})
	if err != nil {
		return httperr.Internal(err.Error())
	}
	return c.JSON(res)
}

func (h *AdminHandler) Pay(c *fiber.Ctx) error {
	uid, _ := c.Locals(middleware.CtxUserIDKey).(string)
	var body struct {
		Amount  int64  `json:"amount"`
		Purpose string `json:"purpose"`
	}
	if err := c.BodyParser(&body); err != nil {
		return httperr.BadRequest("invalid JSON")
	}
	res, err := h.c.Admin.InitiatePayment(c.UserContext(), &adminv1.InitiatePaymentRequest{
		UserID: uid, Amount: body.Amount, Purpose: body.Purpose,
	})
	if err != nil {
		return httperr.BadRequest(err.Error())
	}
	return c.JSON(res)
}

func (h *AdminHandler) RequestCertificate(c *fiber.Ctx) error {
	uid, _ := c.Locals(middleware.CtxUserIDKey).(string)
	var body struct {
		Type string `json:"type"`
	}
	if err := c.BodyParser(&body); err != nil {
		return httperr.BadRequest("invalid JSON")
	}
	res, err := h.c.Admin.RequestCertificate(c.UserContext(), &adminv1.RequestCertificateRequest{
		StudentID: uid, Type: body.Type,
	})
	if err != nil {
		return httperr.Internal(err.Error())
	}
	return c.JSON(res)
}

func (h *AdminHandler) DocsStatus(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"items": []fiber.Map{
		{"id": "doc-1", "type": "Transcript", "status": "ready", "created_at": time.Now().Add(-72 * time.Hour)},
		{"id": "doc-2", "type": "Enrollment Letter", "status": "pending", "created_at": time.Now().Add(-24 * time.Hour)},
		{"id": "doc-3", "type": "Recommendation", "status": "ready", "created_at": time.Now().Add(-12 * time.Hour)},
	}})
}

func (h *AdminHandler) DormInfo(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"block": "A", "room": "203", "floor": 2,
		"roommates":      []string{"Asylzhan T.", "Daulet M."},
		"contract_until": "2026-08-31",
	})
}

func (h *AdminHandler) DormRepair(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"ok": true, "ticket_id": "REP-" + strconv.FormatInt(time.Now().Unix(), 36)})
}

func (h *AdminHandler) Laundry(c *fiber.Ctx) error {
	now := time.Now()
	return c.JSON(fiber.Map{"items": []fiber.Map{
		{"slot": now.Format("Mon 15:00"), "machine": "W-1", "status": "available"},
		{"slot": now.Add(2 * time.Hour).Format("Mon 15:00"), "machine": "W-2", "status": "busy"},
		{"slot": now.Add(4 * time.Hour).Format("Mon 15:00"), "machine": "W-3", "status": "available"},
	}})
}

func (h *AdminHandler) Finance(c *fiber.Ctx) error {
	uid, _ := c.Locals(middleware.CtxUserIDKey).(string)
	rows, err := admPool.Query(c.UserContext(), `
		SELECT id, amount, purpose, status, created_at
		FROM transactions
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT 50`, uid)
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
			fmt.Println("finance scan err:", err)
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "amount": amount, "purpose": purpose,
			"status": status, "created_at": at,
		})
	}
	return c.JSON(fiber.Map{"items": items})
}

func (h *AdminHandler) Scholarship(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"eligible":     true,
		"type":         "Academic Excellence",
		"amount":       85000,
		"currency":     "KZT",
		"valid_until":  "2026-12-31",
		"gpa_required": 3.50,
	})
}

func (h *AdminHandler) LibraryDebts(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"items": []fiber.Map{
		{"book_title": "Clean Code — Robert Martin", "due_date": "2026-05-20", "overdue": false},
		{"book_title": "Designing Data-Intensive Applications", "due_date": "2026-05-12", "overdue": true},
	}})
}

func (h *AdminHandler) LibraryReserve(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"ok": true, "reservation_id": "LIB-" + strconv.FormatInt(time.Now().Unix(), 36)})
}

// ═══════════════════════════════════════════════════════════════════════════
// COMMUNITY HANDLER
// ═══════════════════════════════════════════════════════════════════════════

type CommHandler struct{ c *client.Clients }

func NewComm(c *client.Clients) *CommHandler { return &CommHandler{c: c} }

func (h *CommHandler) Feedback(c *fiber.Ctx) error {
	uid, _ := c.Locals(middleware.CtxUserIDKey).(string)
	var body struct {
		Text string `json:"text"`
		Anon bool   `json:"is_anonymous"`
	}
	if err := c.BodyParser(&body); err != nil {
		return httperr.BadRequest("invalid JSON")
	}
	res, err := h.c.Community.SubmitFeedback(c.UserContext(), &communityv1.SubmitFeedbackRequest{
		StudentID: uid, Text: body.Text, IsAnonymous: body.Anon,
	})
	if err != nil {
		return httperr.Internal(err.Error())
	}
	return c.JSON(res)
}

func (h *CommHandler) RegisterEvent(c *fiber.Ctx) error {
	uid, _ := c.Locals(middleware.CtxUserIDKey).(string)
	eventID := c.Query("event_id")
	res, err := h.c.Community.RegisterForEvent(c.UserContext(), &communityv1.RegisterForEventRequest{
		EventID: eventID, StudentID: uid,
	})
	if err != nil {
		return httperr.BadRequest(err.Error())
	}
	return c.JSON(res)
}

func (h *CommHandler) Book(c *fiber.Ctx) error {
	uid, _ := c.Locals(middleware.CtxUserIDKey).(string)
	spaceID := c.Query("space_id")
	res, err := h.c.Community.BookCoworkingSpace(c.UserContext(), &communityv1.BookCoworkingSpaceRequest{
		SpaceID: spaceID, StudentID: uid,
	})
	if err != nil {
		return httperr.BadRequest(err.Error())
	}
	return c.JSON(res)
}

func (h *CommHandler) MarketplaceAd(c *fiber.Ctx) error {
	uid, _ := c.Locals(middleware.CtxUserIDKey).(string)
	var body struct {
		Title       string `json:"title"`
		Price       int64  `json:"price"`
		Description string `json:"description"`
	}
	if err := c.BodyParser(&body); err != nil {
		return httperr.BadRequest("invalid JSON")
	}
	res, err := h.c.Community.CreateMarketplaceAd(c.UserContext(), &communityv1.CreateMarketplaceAdRequest{
		SellerID: uid, Title: body.Title, Price: body.Price, Description: body.Description,
	})
	if err != nil {
		return httperr.Internal(err.Error())
	}
	return c.JSON(res)
}

func (h *CommHandler) Events(c *fiber.Ctx) error {
	rows, err := commPool.Query(c.UserContext(), `
		SELECT id, title, description, starts_at, capacity, registered, is_paid
		FROM events
		ORDER BY starts_at`)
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
			fmt.Println("events scan err:", err)
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "title": title, "description": desc,
			"starts_at": starts, "capacity": capa, "registered": reg,
			"is_paid": paid, "seats_left": capa - reg,
		})
	}
	return c.JSON(fiber.Map{"items": items})
}

func (h *CommHandler) CancelEvent(c *fiber.Ctx) error {
	uid, _ := c.Locals(middleware.CtxUserIDKey).(string)
	eventID := c.Query("event_id")
	if eventID == "" {
		return httperr.BadRequest("event_id required")
	}
	tag, err := commPool.Exec(c.UserContext(),
		`DELETE FROM event_registrations WHERE student_id=$1 AND event_id=$2`, uid, eventID)
	if err != nil {
		return httperr.Internal(err.Error())
	}
	return c.JSON(fiber.Map{"ok": true, "deleted": tag.RowsAffected()})
}

func (h *CommHandler) Coworking(c *fiber.Ctx) error {
	rows, err := commPool.Query(c.UserContext(), `
		SELECT id, name, floor, seats
		FROM coworking_spaces
		ORDER BY floor, name`)
	if err != nil {
		return httperr.Internal(err.Error())
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var id, name string
		var floor, seats int
		if err := rows.Scan(&id, &name, &floor, &seats); err != nil {
			fmt.Println("coworking scan err:", err)
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "name": name, "floor": floor, "seats": seats,
		})
	}
	return c.JSON(fiber.Map{"items": items})
}

func (h *CommHandler) CancelBooking(c *fiber.Ctx) error {
	uid, _ := c.Locals(middleware.CtxUserIDKey).(string)
	bookingID := c.Query("booking_id")
	if bookingID == "" {
		return httperr.BadRequest("booking_id required")
	}
	tag, err := commPool.Exec(c.UserContext(),
		`DELETE FROM coworking_bookings WHERE id=$1 AND student_id=$2`, bookingID, uid)
	if err != nil {
		return httperr.Internal(err.Error())
	}
	return c.JSON(fiber.Map{"ok": true, "deleted": tag.RowsAffected()})
}

func (h *CommHandler) Marketplace(c *fiber.Ctx) error {
	rows, err := commPool.Query(c.UserContext(), `
		SELECT id, seller_id, title, description, price, status, created_at
		FROM marketplace_items
		ORDER BY created_at DESC
		LIMIT 100`)
	if err != nil {
		return httperr.Internal(err.Error())
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var id, seller, title, status string
		var desc sql.NullString
		var price int64
		var at time.Time
		if err := rows.Scan(&id, &seller, &title, &desc, &price, &status, &at); err != nil {
			fmt.Println("marketplace scan err:", err)
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "seller_id": seller, "title": title,
			"description": desc.String, "price": price,
			"status": status, "created_at": at,
		})
	}
	return c.JSON(fiber.Map{"items": items})
}

func (h *CommHandler) LostFoundReport(c *fiber.Ctx) error {
	uid, _ := c.Locals(middleware.CtxUserIDKey).(string)
	var body struct {
		Kind        string `json:"kind"`
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if err := c.BodyParser(&body); err != nil {
		return httperr.BadRequest("invalid JSON")
	}
	if body.Kind == "" {
		body.Kind = "lost"
	}
	_, err := commPool.Exec(c.UserContext(),
		`INSERT INTO lost_found_items (user_id, kind, title, description) VALUES ($1, $2, $3, $4)`,
		uid, body.Kind, body.Title, body.Description)
	if err != nil {
		return httperr.Internal(err.Error())
	}
	return c.JSON(fiber.Map{"ok": true})
}

func (h *CommHandler) LostFoundList(c *fiber.Ctx) error {
	rows, err := commPool.Query(c.UserContext(), `
		SELECT id, user_id, kind, title, description, created_at
		FROM lost_found_items
		ORDER BY created_at DESC
		LIMIT 100`)
	if err != nil {
		return httperr.Internal(err.Error())
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var id, uid, kind, title, desc string
		var at time.Time
		if err := rows.Scan(&id, &uid, &kind, &title, &desc, &at); err != nil {
			fmt.Println("lost-found scan err:", err)
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "user_id": uid, "kind": kind,
			"title": title, "description": desc, "created_at": at,
		})
	}
	return c.JSON(fiber.Map{"items": items})
}

func (h *CommHandler) NewsFeed(c *fiber.Ctx) error {
	rows, err := commPool.Query(c.UserContext(), `
		SELECT id, title, body, published_at
		FROM news
		ORDER BY published_at DESC
		LIMIT 20`)
	if err != nil {
		return httperr.Internal(err.Error())
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var id, title, body string
		var at time.Time
		if err := rows.Scan(&id, &title, &body, &at); err != nil {
			fmt.Println("news scan err:", err)
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "title": title, "body": body, "published_at": at,
		})
	}
	return c.JSON(fiber.Map{"items": items})
}
