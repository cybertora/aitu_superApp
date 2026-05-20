// Package router wires every REST route to its handler.
package router

import (
	"github.com/gofiber/fiber/v2"

	pkgjwt "github.com/aitu-superapp/aitu-superapp/pkg/jwt"
	"github.com/aitu-superapp/aitu-superapp/pkg/middleware"

	"github.com/aitu-superapp/aitu-superapp/gateway/internal/client"
	"github.com/aitu-superapp/aitu-superapp/gateway/internal/handler"
)

func Register(app *fiber.App, c *client.Clients, jwt *pkgjwt.Issuer) {
	app.Use(middleware.CORS())
	app.Use(middleware.JWTAuth(jwt))

	app.Get("/health", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"status": "ok"}) })
	app.Get("/metrics", func(c *fiber.Ctx) error { return c.SendString("# AITU SuperApp Gateway\n") })

	api := app.Group("/api/v1")

	// ---- Auth ----
	auth := handler.NewAuth(c)
	ag := api.Group("/auth")
	ag.Post("/register", auth.Register)
	ag.Post("/verify-email", auth.Verify)
	ag.Post("/login", auth.Login)
	ag.Post("/refresh", auth.Refresh)
	ag.Post("/logout", auth.Logout)
	ag.Get("/me", auth.Me)

	// ---- Education ----
	edu := handler.NewEdu(c)
	eg := api.Group("/edu")
	// Canonical (return {items: [...]})
	eg.Get("/grades/list", edu.Grades)
	eg.Get("/grades/gpa", edu.GPA)
	eg.Get("/schedule/today", edu.ScheduleToday)
	eg.Get("/schedule/week", edu.ScheduleWeek)
	eg.Get("/attendance/history", edu.AttendanceHistory)
	eg.Post("/attendance/submit", edu.MarkAttendance)
	eg.Get("/courses/catalog", edu.Catalog)
	eg.Post("/courses/enroll", edu.Enroll)
	eg.Delete("/courses/drop", edu.DropCourse)
	eg.Get("/teachers/search", edu.TeacherSearch)
	eg.Get("/teachers/office-hours", edu.OfficeHours)
	eg.Get("/exams/schedule", edu.ExamSchedule)
	// Aliases for frontend (return raw array)
	eg.Get("/schedule", edu.ScheduleArray)
	eg.Get("/grades", edu.GradesArray)
	eg.Get("/gpa", edu.GPA)
	eg.Get("/attendance", edu.AttendanceArray)
	eg.Post("/attendance", edu.MarkAttendance)
	eg.Get("/courses", edu.CoursesArray)
	eg.Get("/exams", edu.ExamsArray)
	eg.Get("/teachers", edu.TeachersArray)

	// ---- Admin/Finance ----
	adm := handler.NewAdmin(c)
	mg := api.Group("/admin")
	mg.Get("/docs/status", adm.DocsStatus)
	mg.Post("/docs/request", adm.RequestCertificate)
	mg.Get("/dormitory/info", adm.DormInfo)
	mg.Post("/dormitory/repair", adm.DormRepair)
	mg.Get("/laundry/status", adm.Laundry)
	mg.Get("/finance/history", adm.Finance)
	mg.Get("/finance/balance", adm.Balance)
	mg.Post("/finance/pay", adm.Pay)
	mg.Get("/scholarship/info", adm.Scholarship)
	mg.Get("/library/debts", adm.LibraryDebts)
	mg.Post("/library/reserve", adm.LibraryReserve)
	// Aliases
	mg.Get("/balance", adm.Balance)
	mg.Get("/finance", adm.FinanceArray)
	mg.Get("/docs", adm.DocsArray)
	mg.Get("/dormitory", adm.DormInfo)
	mg.Get("/laundry", adm.Laundry)
	mg.Get("/scholarship", adm.Scholarship)
	mg.Get("/library", adm.LibraryDebts)

	// ---- Community ----
	com := handler.NewComm(c)
	cg := api.Group("/comm")
	cg.Get("/events/list", com.Events)
	cg.Post("/events/register", com.RegisterEvent)
	cg.Delete("/events/cancel", com.CancelEvent)
	cg.Get("/coworking/list", com.Coworking)
	cg.Post("/coworking/book", com.Book)
	cg.Delete("/coworking/cancel", com.CancelBooking)
	cg.Get("/marketplace/items", com.Marketplace)
	cg.Post("/marketplace/create", com.MarketplaceAd)
	cg.Post("/lost-found/report", com.LostFoundReport)
	cg.Get("/lost-found/list", com.LostFoundList)
	cg.Get("/news/feed", com.NewsFeed)
	cg.Post("/feedback", com.Feedback)
	// Aliases (raw array)
	cg.Get("/events", com.EventsArray)
	cg.Get("/coworking", com.CoworkingArray)
	cg.Get("/marketplace", com.MarketplaceArray)
	cg.Get("/news", com.NewsArray)
	cg.Get("/lost-found", com.LostFoundArray)
}
