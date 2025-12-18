package initialize

import (
	"fmt"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/flipped-aurora/gin-vue-admin/server/plugin/email"
	"github.com/flipped-aurora/gin-vue-admin/server/utils/plugin"
	"github.com/gin-gonic/gin"
)

// PluginInit initializes the plugins with the given router group.
func PluginInit(group *gin.RouterGroup, Plugin ...plugin.Plugin) {
	for i := range Plugin {
		// Create a subgroup with the plugin's router path.
		PluginGroup := group.Group(Plugin[i].RouterPath())
		// Register the plugin's routes and handlers to the subgroup.
		Plugin[i].Register(PluginGroup)
	}
}

// InstallPlugin installs the plugins on the given router engine.
func InstallPlugin(Router *gin.Engine) {
	// Create a public group for routes that do not require authentication.
	PublicGroup := Router.Group("")
	fmt.Println("Installing public plugins... ", PublicGroup)

	// Create a private group for routes that require authentication.
	PrivateGroup := Router.Group("")
	fmt.Println("Installing private plugins... ", PrivateGroup)
	// Apply JWT authentication and Casbin authorization middleware to the private group.
	PrivateGroup.Use(middleware.JWTAuth()).Use(middleware.CasbinHandler())
	// Initialize and register an email plugin with the specified configuration.
	// This is an example of associating plugins with roles; the import can be switched between local and online repository modes for the same effect.
	PluginInit(PrivateGroup, email.CreateEmailPlug(
		global.GVA_CONFIG.Email.To,
		global.GVA_CONFIG.Email.From,
		global.GVA_CONFIG.Email.Host,
		global.GVA_CONFIG.Email.Secret,
		global.GVA_CONFIG.Email.Nickname,
		global.GVA_CONFIG.Email.Port,
		global.GVA_CONFIG.Email.IsSSL,
	))
}
