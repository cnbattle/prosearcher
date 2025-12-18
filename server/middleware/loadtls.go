package middleware

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/unrolled/secure"
)

// LoadTls middleware enforces HTTPS by redirecting HTTP requests to HTTPS.
func LoadTls() gin.HandlerFunc {
	return func(c *gin.Context) {
		middleware := secure.New(secure.Options{
			SSLRedirect: true,
			SSLHost:     "localhost:443",
		})
		err := middleware.Process(c.Writer, c.Request)
		if err != nil {
			// If there is an error, do not proceed further.
			fmt.Println(err)
			return
		}
		// Continue to process the request.
		c.Next()
	}
}
