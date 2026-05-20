package mailer

import (
	"strings"
	"testing"
)

func TestSendVerification_TemplateRenders(t *testing.T) {
	m := New("smtp.example.com", 587, "u", "p", "from@example.com")
	// Drive only the template branch — avoid actual SMTP I/O.
	var buf strings.Builder
	if err := verifyTpl.Execute(&buf, VerifyData{Name: "Rasul", Code: "123456"}); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "123456") {
		t.Fatal("code not rendered")
	}
	if !strings.Contains(out, "Rasul") {
		t.Fatal("name not rendered")
	}
	_ = m
}

func TestSendNotification_TemplateRenders(t *testing.T) {
	var buf strings.Builder
	if err := notifyTpl.Execute(&buf, NotifyData{Title: "Hi", Body: "Test"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "Hi") {
		t.Fatal("title missing")
	}
}
