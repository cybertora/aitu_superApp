// Package nats wires Community into the bus.
//
// Publishes: comm.feedback.new
// Subscribes: fin.payment.success → mark registration paid
package nats

import (
	"context"
	"encoding/json"

	"github.com/rs/zerolog"

	"github.com/aitu-superapp/aitu-superapp/pkg/natsclient"
	"github.com/aitu-superapp/aitu-superapp/services/community/internal/usecase"
)

// Publisher implements domain.Publisher.
type Publisher struct{ cli *natsclient.Client }

// NewPublisher wires the publisher.
func NewPublisher(cli *natsclient.Client) *Publisher { return &Publisher{cli: cli} }

// FeedbackEvent is the payload of comm.feedback.new.
type FeedbackEvent struct {
	StudentID   string `json:"student_id"`
	Text        string `json:"text"`
	IsAnonymous bool   `json:"is_anonymous"`
}

// PublishFeedback emits the comm.feedback.new event.
func (p *Publisher) PublishFeedback(ctx context.Context, studentID, text string, anon bool) error {
	return p.cli.Publish(ctx, "comm.feedback.new", FeedbackEvent{
		StudentID: studentID, Text: text, IsAnonymous: anon,
	})
}

// Subscriber binds Community to upstream events.
type Subscriber struct {
	cli *natsclient.Client
	uc  *usecase.Community
	log zerolog.Logger
}

// NewSubscriber wires the subscriber.
func NewSubscriber(cli *natsclient.Client, uc *usecase.Community, log zerolog.Logger) *Subscriber {
	return &Subscriber{cli: cli, uc: uc, log: log}
}

type paymentEvt struct {
	UserID string `json:"user_id"`
	// Optional fields — populated if Admin enriches the event later.
	EventID string `json:"event_id,omitempty"`
	Amount  int64  `json:"amount"`
}

// Run starts the durable consumer.
func (s *Subscriber) Run() error {
	return s.cli.Subscribe("fin.payment.success", "community-payments", func(ctx context.Context, env natsclient.Envelope) error {
		var e paymentEvt
		if err := json.Unmarshal(env.Data, &e); err != nil {
			return err
		}
		if e.EventID == "" {
			// No event linkage → nothing to mark.
			return nil
		}
		return s.uc.HandlePaymentSuccess(ctx, e.EventID, e.UserID)
	})
}
