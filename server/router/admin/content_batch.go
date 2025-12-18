package admin

import (
	v1 "github.com/flipped-aurora/gin-vue-admin/server/api/v1"
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/gin-gonic/gin"
)

type ContentBatchRouter struct {
}

// InitContentBatchRouter Initialize contentBatch route information
func (s *ContentBatchRouter) InitContentBatchRouter(Router *gin.RouterGroup) {
	contentBatchRouter := Router.Group("contentBatch").Use(middleware.OperationRecord())
	contentBatchRouterWithoutRecord := Router.Group("contentBatch")
	var contentBatchApi = v1.ApiGroupApp.AdminApiGroup.ContentBatchApi
	{
		contentBatchRouter.POST("createContentBatch", contentBatchApi.CreateContentBatch)             // Create contentBatch
		contentBatchRouter.DELETE("deleteContentBatch", contentBatchApi.DeleteContentBatch)           // Delete contentBatch
		contentBatchRouter.DELETE("deleteContentBatchByIds", contentBatchApi.DeleteContentBatchByIds) // Batch delete contentBatch
		contentBatchRouter.PUT("updateContentBatch", contentBatchApi.UpdateContentBatch)              // Update contentBatch
	}
	{
		contentBatchRouterWithoutRecord.GET("findContentBatch", contentBatchApi.FindContentBatch)              // Get contentBatch by ID
		contentBatchRouterWithoutRecord.GET("findContentBatchForSn", contentBatchApi.FindContentBatchForSn)    // Get contentBatch by BatchSN
		contentBatchRouterWithoutRecord.GET("getContentBatchList", contentBatchApi.GetContentBatchList)        // Get contentBatch list
		contentBatchRouterWithoutRecord.POST("createContentBatchUser", contentBatchApi.CreateContentBatchUser) // Create contentBatchUser
		contentBatchRouterWithoutRecord.POST("submitBatch", contentBatchApi.SubmitBatch)
		contentBatchRouterWithoutRecord.GET("template", contentBatchApi.Template)

	}
}
