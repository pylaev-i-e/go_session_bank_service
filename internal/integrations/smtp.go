package integrations

import (
	"crypto/tls"
	"errors"
	"strconv"

	"github.com/go-mail/mail/v2"
)

type Mailer struct {
	host string
	port int
	user string
	pass string
}

func NewMailer(host, port, user, pass string) *Mailer {
	p, _ := strconv.Atoi(port)
	return &Mailer{host: host, port: p, user: user, pass: pass}
}

func (m *Mailer) Send(to, subject, body string) error {
	if m.host == "" || m.port == 0 {
		return errors.New("smtp is not configured")
	}
	msg := mail.NewMessage()
	from := m.user
	if from == "" {
		from = "noreply@localhost"
	}
	msg.SetHeader("From", from)
	msg.SetHeader("To", to)
	msg.SetHeader("Subject", subject)
	msg.SetBody("text/html", body)
	d := mail.NewDialer(m.host, m.port, m.user, m.pass)
	d.TLSConfig = &tls.Config{
		ServerName:         m.host,
		InsecureSkipVerify: false,
	}
	return d.DialAndSend(msg)
}
