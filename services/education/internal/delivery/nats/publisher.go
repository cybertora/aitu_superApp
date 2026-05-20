// Package nats implements domain.Publisher using the shared natsclient.
package nats

import (
	"context"

	"github.com/aitu-superapp/aitu-superapp/pkg/natsclient"
	"github.com/aitu-superapp/aitu-superapp/services/education/internal/domain"
)

// Publisher wraps a *natsclient.Client and emits Education-domain events.
type Publisher struct {
	cli *natsclient.Client
}

// NewPublisher constructs a Publisher.
func NewPublisher(cli *natsclient.Client) *Publisher { return &Publisher{cli: cli} }

// PublishAttendanceMarked → "edu.attendance.marked".
func (p *Publisher) PublishAttendanceMarked(ctx context.Context, e domain.AttendanceMarkedEvent) error {
	return p.cli.Publish(ctx, "edu.attendance.marked", e)
}

// PublishGradePosted → "edu.grade.posted".
func (p *Publisher) PublishGradePosted(ctx context.Context, e domain.GradePostedEvent) error {
	return p.cli.Publish(ctx, "edu.grade.posted", e)
}
