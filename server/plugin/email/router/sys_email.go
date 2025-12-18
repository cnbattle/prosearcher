package router

import (
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/flipped-aurora/gin-vue-admin/server/plugin/email/api"
	"github.com/gin-gonic/gin"
)

type EmailRouter struct{}

// InitEmailRouter initializes the email-related routes
func (s *EmailRouter) InitEmailRouter(Router *gin.RouterGroup) {
	emailRouter := Router.Use(middleware.OperationRecord())

	// Instantiate the EmailApi from the plugin's api package
	EmailApi := api.EmailApi{}

	// Define the route for sending a test email
	emailRouter.POST("emailTest", EmailApi.EmailTest) // Send a test email

	// Define the route for sending an email with specified parameters
	emailRouter.POST("sendEmail", EmailApi.SendEmail) // Send an email
}
