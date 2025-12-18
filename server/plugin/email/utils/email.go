package utils

import (
	"crypto/tls"
	"fmt"
	"net/smtp"
	"strings"

	"github.com/flipped-aurora/gin-vue-admin/server/plugin/email/global"
	"github.com/jordan-wright/email"
)

func Email(To, subject string, body string) error {
	to := strings.Split(To, ",")
	return send(to, subject, body)
}

func ErrorToEmail(subject string, body string) error {
	to := strings.Split(global.GlobalConfig.To, ",")
	if to[len(to)-1] == "" {
		to = to[:len(to)-1]
	}
	return send(to, subject, body)
}

func EmailTest(subject string, body string) error {
	to := []string{global.GlobalConfig.To}
	return send(to, subject, body)
}

// Sends an email to the specified recipients with the given subject and body.
func send(to []string, subject string, body string) error {
	from := global.GlobalConfig.From
	nickname := global.GlobalConfig.Nickname
	secret := global.GlobalConfig.Secret
	host := global.GlobalConfig.Host
	port := global.GlobalConfig.Port
	isSSL := global.GlobalConfig.IsSSL

	// Create an email instance
	e := email.NewEmail()

	// Set the sender's nickname and address
	if nickname != "" {
		e.From = fmt.Sprintf("%s <%s>", nickname, from)
	} else {
		e.From = from
	}

	// Set the recipient(s)
	e.To = to

	// Set the email subject
	e.Subject = subject

	// Set the HTML body of the email
	e.HTML = []byte(body)

	// Set SMTP authentication information
	auth := smtp.PlainAuth("", from, secret, host)

	// Construct the SMTP server address
	hostAddr := fmt.Sprintf("%s:%d", host, port)

	// Send the email based on whether SSL is enabled
	var err error
	if isSSL {
		err = e.SendWithTLS(hostAddr, auth, &tls.Config{ServerName: host})
	} else {
		err = e.Send(hostAddr, auth)
	}

	return err
}
