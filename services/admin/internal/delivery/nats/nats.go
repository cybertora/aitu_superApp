// Package nats wires Admin into the NATS bus.
//
// Subscriptions:
//
//	edu.attendance.marked → email warning if rate < 70%
//	edu.grade.posted      → email "new grade posted"
//	comm.feedback.new     → insert support_tickets row
//
// Publication:
//
//	fin.payment.success   → published from usecase.Finance.InitiatePayment
package nats

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/rs/zerolog"

	"github.com/aitu-superapp/aitu-superapp/pkg/natsclient"
	"github.com/aitu-superapp/aitu-superapp/services/admin/internal/domain"
)

// Publisher implements domain.Publisher.
type Publisher struct{ cli *natsclient.Client }

// NewPublisher constructs a Publisher.
func NewPublisher(cli *natsclient.Client) *Publisher { return &Publisher{cli: cli} }

// PaymentSuccessEvent is the wire payload of fin.payment.success.
type PaymentSuccessEvent struct {
	UserID string `json:"user_id"`
	Amount int64  `json:"amount"`
}

// PublishPaymentSuccess publishes the fin.payment.success event.
func (p *Publisher) PublishPaymentSuccess(ctx context.Context, userID string, amount int64) error {
	return p.cli.Publish(ctx, "fin.payment.success", PaymentSuccessEvent{UserID: userID, Amount: amount})
}

// Subscriber wires Admin reactions to Education / Community events.
type Subscriber struct {
	cli     *natsclient.Client
	users   domain.UserRepository
	support domain.SupportRepository
	mailer  domain.Mailer
	log     zerolog.Logger
}

// NewSubscriber returns a Subscriber.
func NewSubscriber(cli *natsclient.Client, u domain.UserRepository, sup domain.SupportRepository, m domain.Mailer, log zerolog.Logger) *Subscriber {
	return &Subscriber{cli: cli, users: u, support: sup, mailer: m, log: log}
}

// Run starts all durable consumers.
func (s *Subscriber) Run() error {
	if err := s.cli.Subscribe("edu.attendance.marked", "admin-attendance", s.onAttendance); err != nil {
		return fmt.Errorf("subscribe attendance: %w", err)
	}
	if err := s.cli.Subscribe("edu.grade.posted", "admin-grade", s.onGrade); err != nil {
		return fmt.Errorf("subscribe grade: %w", err)
	}
	if err := s.cli.Subscribe("comm.feedback.new", "admin-feedback", s.onFeedback); err != nil {
		return fmt.Errorf("subscribe feedback: %w", err)
	}
	s.log.Info().Msg("admin: NATS subscribers running")
	return nil
}

// ----- handlers -----

type attendanceEvt struct {
	StudentID  string  `json:"student_id"`
	ScheduleID string  `json:"schedule_id"`
	Status     string  `json:"status"`
	Rate       float64 `json:"rate"`
}

func (s *Subscriber) onAttendance(ctx context.Context, env natsclient.Envelope) error {
	var e attendanceEvt
	if err := json.Unmarshal(env.Data, &e); err != nil {
		return err
	}
	if e.Rate >= 0.70 {
		return nil
	}
	u, err := s.users.GetByID(ctx, e.StudentID)
	if err != nil || u == nil {
		return nil
	}
	body := fmt.Sprintf(
		"Hello %s, your overall attendance rate has dropped to %.0f%%. Per AITU policy, anything below 70%% may affect your eligibility for exams.",
		u.FullName, e.Rate*100,
	)
	return s.mailer.SendNotification(u.Email, "Attendance warning", body)
}

type gradeEvt struct {
	StudentID   string  `json:"student_id"`
	SubjectName string  `json:"subject_name"`
	Grade       float64 `json:"grade"`
	Letter      string  `json:"letter"`
}

func (s *Subscriber) onGrade(ctx context.Context, env natsclient.Envelope) error {
	var e gradeEvt
	if err := json.Unmarshal(env.Data, &e); err != nil {
		return err
	}
	u, err := s.users.GetByID(ctx, e.StudentID)
	if err != nil || u == nil {
		return nil
	}
	body := fmt.Sprintf(
		"Hello %s, your %s grade has just been posted: %.0f (%s).",
		u.FullName, e.SubjectName, e.Grade, e.Letter,
	)
	return s.mailer.SendNotification(u.Email, "New grade posted", body)
}

type feedbackEvt struct {
	StudentID   string `json:"student_id"`
	Text        string `json:"text"`
	IsAnonymous bool   `json:"is_anonymous"`
}

func (s *Subscriber) onFeedback(ctx context.Context, env natsclient.Envelope) error {
	var e feedbackEvt
	if err := json.Unmarshal(env.Data, &e); err != nil {
		return err
	}
	uid := e.StudentID
	if e.IsAnonymous {
		uid = ""
	}
	_, err := s.support.Create(ctx, domain.SupportTicket{UserID: uid, Text: e.Text})
	return err
}
