package admin

import (
	v1 "github.com/flipped-aurora/gin-vue-admin/server/api/v1"
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/gin-gonic/gin"
)

type ContentCenterRouter struct {
}

// InitContentCenterRouter Initialize route information for the contentCenter table
func (s *ContentCenterRouter) InitContentCenterRouter(Router *gin.RouterGroup) {
	contentCenterRouter := Router.Group("contentCenter").Use(middleware.OperationRecord())
	contentCenterRouterWithoutRecord := Router.Group("contentCenter")
	var contentCenterApi = v1.ApiGroupApp.AdminApiGroup.ContentCenterApi
	{
		contentCenterRouter.POST("createContentCenter", contentCenterApi.CreateContentCenter)             // Create contentCenter table
		contentCenterRouter.POST("createContentCenterUser", contentCenterApi.CreateContentCenterUser)     // Create contentCenter table
		contentCenterRouter.DELETE("deleteContentCenter", contentCenterApi.DeleteContentCenter)           // Delete contentCenter table
		contentCenterRouter.DELETE("deleteContentCenterByIds", contentCenterApi.DeleteContentCenterByIds) // Batch delete contentCenter table
		contentCenterRouter.PUT("updateContentCenter", contentCenterApi.UpdateContentCenter)              // Update contentCenter table
		contentCenterRouter.POST("applyToAll", contentCenterApi.ApplyToAll)
	}
	{
		contentCenterRouterWithoutRecord.GET("findContentCenter", contentCenterApi.FindContentCenter)                   // Get contentCenter table by ID
		contentCenterRouterWithoutRecord.GET("getContentCenterList", contentCenterApi.GetContentCenterList)             // Get contentCenter table list
		contentCenterRouterWithoutRecord.GET("getContentCenterListUser", contentCenterApi.GetContentCenterInfoListUser) // Get contentCenter table list
		contentCenterRouterWithoutRecord.GET("exportCSV", contentCenterApi.ExportCSV)                                   // Get contentCenter table list
	}
}
