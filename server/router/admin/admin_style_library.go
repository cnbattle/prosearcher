package admin

import (
	v1 "github.com/flipped-aurora/gin-vue-admin/server/api/v1"
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/gin-gonic/gin"
)

type StyleLibraryRouter struct {
}

// InitStyleLibraryRouter Initialize route information for the styleLibrary table
func (s *StyleLibraryRouter) InitStyleLibraryRouter(Router *gin.RouterGroup) {
	styleLibraryRouter := Router.Group("styleLibrary").Use(middleware.OperationRecord())
	styleLibraryRouterWithoutRecord := Router.Group("styleLibrary")
	var styleLibraryApi = v1.ApiGroupApp.AdminApiGroup.StyleLibraryApi
	{
		styleLibraryRouter.POST("createStyleLibrary", styleLibraryApi.CreateStyleLibrary)             // Create styleLibrary table
		styleLibraryRouter.DELETE("deleteStyleLibrary", styleLibraryApi.DeleteStyleLibrary)           // Delete styleLibrary table
		styleLibraryRouter.DELETE("deleteStyleLibraryByIds", styleLibraryApi.DeleteStyleLibraryByIds) // Batch delete styleLibrary table
		styleLibraryRouter.PUT("updateStyleLibrary", styleLibraryApi.UpdateStyleLibrary)              // Update styleLibrary table
	}
	{
		styleLibraryRouterWithoutRecord.GET("findStyleLibrary", styleLibraryApi.FindStyleLibrary)                     // Get styleLibrary table by ID
		styleLibraryRouterWithoutRecord.GET("getStyleLibraryList", styleLibraryApi.GetStyleLibraryList)               // Get styleLibrary table list
		styleLibraryRouterWithoutRecord.GET("getStyleLibraryListForUser", styleLibraryApi.GetStyleLibraryListForUser) // Get Style list for user
	}
}
