package mail

import (
	"os"
	"testing"
)

func TestSendEmail(t *testing.T) {
	sender := NewMailSender("smtp.qq.com", 587, os.Getenv("SMTP_ACCOUNT"), os.Getenv("SMTP_PASSWORD"))
	err := sender.SendEmail(os.Getenv("SMTP_ACCOUNT"), "Test Subject", "Test Body")
	if err != nil {
		t.Errorf("Failed to send email: %v", err)
		return
	}
	t.Logf("Email sent successfully")
}