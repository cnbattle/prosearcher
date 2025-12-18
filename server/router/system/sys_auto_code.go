package system

import (
	v1 "github.com/flipped-aurora/gin-vue-admin/server/api/v1"
	"github.com/gin-gonic/gin"
)

type AutoCodeRouter struct{}

// InitAutoCodeRouter initializes the routing for auto-code operations.
// It sets up various endpoints under the "autoCode" group.
func (s *AutoCodeRouter) InitAutoCodeRouter(Router *gin.RouterGroup) {
	autoCodeRouter := Router.Group("autoCode")               // Create a new route group for auto-code
	autoCodeApi := v1.ApiGroupApp.SystemApiGroup.AutoCodeApi // Get the auto-code API handler

	// Define the routes within the auto-code group
	{
		autoCodeRouter.GET("getDB", autoCodeApi.GetDB)                  // Get databases
		autoCodeRouter.GET("getTables", autoCodeApi.GetTables)          // Get tables for a specific database
		autoCodeRouter.GET("getColumn", autoCodeApi.GetColumn)          // Get all column information for a specified table
		autoCodeRouter.POST("preview", autoCodeApi.PreviewTemp)         // Preview auto-generated code
		autoCodeRouter.POST("createTemp", autoCodeApi.CreateTemp)       // Create auto-generated code
		autoCodeRouter.POST("createPackage", autoCodeApi.CreatePackage) // Create a package
		autoCodeRouter.POST("getPackage", autoCodeApi.GetPackage)       // Get a package
		autoCodeRouter.POST("delPackage", autoCodeApi.DelPackage)       // Delete a package
		autoCodeRouter.POST("createPlug", autoCodeApi.AutoPlug)         // Auto plugin package template
		autoCodeRouter.POST("installPlugin", autoCodeApi.InstallPlugin) // Install a plugin automatically
		autoCodeRouter.POST("pubPlug", autoCodeApi.PubPlug)             // Package a plugin
	}
}
