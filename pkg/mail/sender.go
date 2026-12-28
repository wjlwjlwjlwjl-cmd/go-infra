package mail

import (
	"gopkg.in/gomail.v2"
)

type MailSender struct {
	SMTPHost string
	SMTPPort int
	SMTPAccount string
	SMTPPassword string
}

func NewMailSender(smtpHost string, smtpPort int, smtpAccount string, smtpPassword string) *MailSender {
	return &MailSender{
		SMTPHost: smtpHost,
		SMTPPort: smtpPort,
		SMTPAccount: smtpAccount,
		SMTPPassword: smtpPassword,
	}
}
func (sender *MailSender) SendEmail(to string, subject string, body string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", sender.SMTPAccount)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)

	d := gomail.NewDialer(sender.SMTPHost, sender.SMTPPort, 
		sender.SMTPAccount, sender.SMTPPassword)
	return d.DialAndSend(m)
}