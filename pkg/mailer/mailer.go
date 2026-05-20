// Package mailer is a thin wrapper around gomail.v2 configured for Gmail SMTP.
//
// SMTP credentials come from env: SMTP_HOST, SMTP_PORT, SMTP_USER, SMTP_PASSWORD,
// SMTP_FROM. The "From" address must match SMTP_USER for Gmail when using App
// Passwords. The package also ships a minimal HTML template for verification
// codes and arbitrary notification emails.
package mailer

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"os"
	"strconv"

	"gopkg.in/gomail.v2"
)

// Mailer sends transactional emails.
type Mailer struct {
	host     string
	port     int
	user     string
	password string
	from     string
}

// FromEnv builds a Mailer from environment variables.
func FromEnv() (*Mailer, error) {
	host := os.Getenv("SMTP_HOST")
	user := os.Getenv("SMTP_USER")
	pwd := os.Getenv("SMTP_PASSWORD")
	from := os.Getenv("SMTP_FROM")
	if host == "" || user == "" || pwd == "" || from == "" {
		return nil, errors.New("mailer: SMTP_* env vars required")
	}
	portStr := os.Getenv("SMTP_PORT")
	if portStr == "" {
		portStr = "587"
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, fmt.Errorf("mailer: bad SMTP_PORT: %w", err)
	}
	return &Mailer{host: host, port: port, user: user, password: pwd, from: from}, nil
}

// New explicit constructor (for tests).
func New(host string, port int, user, password, from string) *Mailer {
	return &Mailer{host: host, port: port, user: user, password: password, from: from}
}

// Send delivers a multipart text+HTML email.
func (m *Mailer) Send(to, subject, html string) error {
	msg := gomail.NewMessage()
	msg.SetHeader("From", m.from)
	msg.SetHeader("To", to)
	msg.SetHeader("Subject", subject)
	msg.SetBody("text/html", html)

	d := gomail.NewDialer(m.host, m.port, m.user, m.password)
	return d.DialAndSend(msg)
}

// ------- Templates -------

var (
	verifyTpl = template.Must(template.New("verify").Parse(`
<!DOCTYPE html>
<html><body style="font-family:Inter,Arial,sans-serif;background:#f6f7fb;padding:32px">
  <div style="max-width:480px;margin:auto;background:white;border-radius:16px;padding:32px;box-shadow:0 4px 14px rgba(0,0,0,.05)">
    <h1 style="color:#003DA5;margin:0 0 12px">AITU SuperApp</h1>
    <p style="font-size:15px;color:#222">Hello, {{.Name}}!</p>
    <p style="color:#444">Use the verification code below to activate your account:</p>
    <div style="font-size:32px;font-weight:bold;color:#FFD100;background:#003DA5;border-radius:12px;padding:18px;text-align:center;letter-spacing:8px;margin:18px 0">{{.Code}}</div>
    <p style="color:#888;font-size:13px">Code expires in 10 minutes. If you didn't request it, just ignore this email.</p>
  </div>
</body></html>`))

	notifyTpl = template.Must(template.New("notify").Parse(`
<!DOCTYPE html>
<html><body style="font-family:Inter,Arial,sans-serif;background:#f6f7fb;padding:32px">
  <div style="max-width:540px;margin:auto;background:white;border-radius:16px;padding:32px;box-shadow:0 4px 14px rgba(0,0,0,.05)">
    <h2 style="color:#003DA5;margin:0 0 12px">{{.Title}}</h2>
    <p style="font-size:15px;color:#222">{{.Body}}</p>
    <p style="color:#888;font-size:13px;margin-top:24px">— AITU SuperApp</p>
  </div>
</body></html>`))
)

// VerifyData feeds the verify template.
type VerifyData struct{ Name, Code string }

// NotifyData feeds the notify template.
type NotifyData struct{ Title, Body string }

// SendVerification emails a 6-digit code.
func (m *Mailer) SendVerification(to, name, code string) error {
	var buf bytes.Buffer
	if err := verifyTpl.Execute(&buf, VerifyData{Name: name, Code: code}); err != nil {
		return err
	}
	return m.Send(to, "Your AITU SuperApp verification code", buf.String())
}

// SendNotification emails a generic title+body.
func (m *Mailer) SendNotification(to, title, body string) error {
	var buf bytes.Buffer
	if err := notifyTpl.Execute(&buf, NotifyData{Title: title, Body: body}); err != nil {
		return err
	}
	return m.Send(to, title, buf.String())
}
