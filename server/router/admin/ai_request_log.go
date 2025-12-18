package admin

import (
	"github.com/flipped-aurora/gin-vue-admin/server/api/v1"
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/gin-gonic/gin"
)

type AiRequestLogRouter struct {
}

// InitAiRequestLogRouter Initialize aiRequestLog route information
func (s *AiRequestLogRouter) InitAiRequestLogRouter(Router *gin.RouterGroup) {
	aiRequestLogRouter := Router.Group("aiRequestLog").Use(middleware.OperationRecord())
	aiRequestLogRouterWithoutRecord := Router.Group("aiRequestLog")
	var aiRequestLogApi = v1.ApiGroupApp.AdminApiGroup.AiRequestLogApi
	{
		aiRequestLogRouter.POST("createAiRequestLog", aiRequestLogApi.CreateAiRequestLog)   // Create aiRequestLog
		aiRequestLogRouter.DELETE("deleteAiRequestLog", aiRequestLogApi.DeleteAiRequestLog) // Delete aiRequestLog
		aiRequestLogRouter.DELETE("deleteAiRequestLogByIds", aiRequestLogApi.DeleteAiRequestLogByIds) // Batch delete aiRequestLog
		aiRequestLogRouter.PUT("updateAiRequestLog", aiRequestLogApi.UpdateAiRequestLog)    // Update aiRequestLog
	}
	{
		aiRequestLogRouterWithoutRecord.GET("findAiRequestLog", aiRequestLogApi.FindAiRequestLog)        // Get aiRequestLog by ID
		aiRequestLogRouterWithoutRecord.GET("getAiRequestLogList", aiRequestLogApi.GetAiRequestLogList)  // Get aiRequestLog list
	}
}