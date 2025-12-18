package service

import (
	"github.com/flipped-aurora/gin-vue-admin/server/plugin/email/utils"
)

// EmailService struct for email service
type EmailService struct{}

// EmailTest sends an email for testing purposes
// @function: EmailTest
// @description: Send an email test
// @return: err error
func (e *EmailService) EmailTest() (err error) {
	subject := "test"
	body := "test"
	err = utils.EmailTest(subject, body)
	return err
}

// SendEmail sends an email to the specified recipient with the given subject and body
// @function: SendEmail
// @description: Send an email
// @params to string   Recipient's email address
// @params subject string   Email subject
// @params body string   Email body
// @return: err error
func (e *EmailService) SendEmail(to, subject, body string) (err error) {
	err = utils.Email(to, subject, body)
	return err
}
