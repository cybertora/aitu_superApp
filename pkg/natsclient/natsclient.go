// Package natsclient wraps nats.go with JetStream helpers used by the
// AITU SuperApp services.
//
// Streams created on startup: EDU (edu.>), FIN (fin.>), COMM (comm.>).
// Each subscriber is a durable consumer with manual ACK and 3-retry
// dead-letter routing to <subject>.dlq.
package natsclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/rs/zerolog"
)

// Envelope is the canonical payload schema for every JetStream message we
// publish. It carries a schema version, a stable event id and the actual
// data as raw JSON.
type Envelope struct {
	V          int             `json:"v"`
	EventID    string          `json:"event_id"`
	OccurredAt time.Time       `json:"occurred_at"`
	Subject    string          `json:"subject"`
	Data       json.RawMessage `json:"data"`
}

// Client holds the active NATS + JetStream contexts.
type Client struct {
	conn *nats.Conn
	js   nats.JetStreamContext
	log  zerolog.Logger
}

// Connect dials NATS and ensures the three streams exist.
func Connect(url string, log zerolog.Logger) (*Client, error) {
	conn, err := nats.Connect(url,
		nats.Name("aitu-superapp"),
		nats.MaxReconnects(-1),
		nats.ReconnectWait(time.Second),
		nats.Timeout(5*time.Second),
	)
	if err != nil {
		return nil, fmt.Errorf("nats: connect: %w", err)
	}
	js, err := conn.JetStream()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("nats: jetstream ctx: %w", err)
	}

	c := &Client{conn: conn, js: js, log: log}
	if err := c.ensureStreams(); err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

// Close drains and closes the underlying NATS connection.
func (c *Client) Close() {
	if c.conn != nil {
		_ = c.conn.Drain()
	}
}

// Conn returns the raw connection (used in healthchecks).
func (c *Client) Conn() *nats.Conn { return c.conn }

// JS returns the JetStream context.
func (c *Client) JS() nats.JetStreamContext { return c.js }

func (c *Client) ensureStreams() error {
	streams := []nats.StreamConfig{
		{Name: "EDU",  Subjects: []string{"edu.>"},  Retention: nats.LimitsPolicy, MaxAge: 7 * 24 * time.Hour},
		{Name: "FIN",  Subjects: []string{"fin.>"},  Retention: nats.LimitsPolicy, MaxAge: 7 * 24 * time.Hour},
		{Name: "COMM", Subjects: []string{"comm.>"}, Retention: nats.LimitsPolicy, MaxAge: 7 * 24 * time.Hour},
	}
	for _, s := range streams {
		_, err := c.js.StreamInfo(s.Name)
		if err == nil {
			continue
		}
		if !errors.Is(err, nats.ErrStreamNotFound) {
			return fmt.Errorf("nats: stream info %s: %w", s.Name, err)
		}
		if _, err := c.js.AddStream(&s); err != nil {
			return fmt.Errorf("nats: add stream %s: %w", s.Name, err)
		}
		c.log.Info().Str("stream", s.Name).Msg("jetstream stream ensured")
	}
	return nil
}

// Publish marshals data with the canonical envelope and publishes it.
func (c *Client) Publish(ctx context.Context, subject string, data any) error {
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	env := Envelope{
		V:          1,
		EventID:    fmt.Sprintf("%d", time.Now().UnixNano()),
		OccurredAt: time.Now().UTC(),
		Subject:    subject,
		Data:       raw,
	}
	payload, _ := json.Marshal(env)
	_, err = c.js.Publish(subject, payload, nats.Context(ctx))
	return err
}

// Handler is the user-supplied subscriber callback. Returning an error
// triggers re-delivery; nil ACKs the message.
type Handler func(ctx context.Context, env Envelope) error

// Subscribe creates a durable JetStream consumer with manual ACK, 3 retries
// and DLQ publishing to "<subject>.dlq".
func (c *Client) Subscribe(subject, durable string, h Handler) error {
	const maxDeliver = 3
	_, err := c.js.Subscribe(subject, func(msg *nats.Msg) {
		var env Envelope
		if err := json.Unmarshal(msg.Data, &env); err != nil {
			c.log.Error().Err(err).Str("subject", subject).Msg("nats: bad payload, dropping")
			_ = msg.Ack()
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := h(ctx, env); err != nil {
			meta, _ := msg.Metadata()
			c.log.Warn().Err(err).Str("subject", subject).
				Uint64("delivery", deliveryCount(meta)).
				Msg("nats: handler failed")

			if meta != nil && meta.NumDelivered >= maxDeliver {
				if pubErr := c.Publish(ctx, subject+".dlq", env); pubErr != nil {
					c.log.Error().Err(pubErr).Msg("nats: failed to publish DLQ")
				}
				_ = msg.Ack()
				return
			}
			_ = msg.NakWithDelay(2 * time.Second)
			return
		}
		_ = msg.Ack()
	},
		nats.Durable(durable),
		nats.ManualAck(),
		nats.MaxDeliver(maxDeliver),
		nats.AckWait(30*time.Second),
	)
	return err
}

func deliveryCount(m *nats.MsgMetadata) uint64 {
	if m == nil {
		return 0
	}
	return m.NumDelivered
}
