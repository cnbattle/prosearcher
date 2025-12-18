package admin

import (
	v1 "github.com/flipped-aurora/gin-vue-admin/server/api/v1"
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/gin-gonic/gin"
)

type GeneratingTemplateRouter struct {
}

// InitGeneratingTemplateRouter Initialize generatingTemplate route information
func (s *GeneratingTemplateRouter) InitGeneratingTemplateRouter(Router *gin.RouterGroup) {
	generatingTemplateRouter := Router.Group("generatingTemplate").Use(middleware.OperationRecord())
	generatingTemplateRouterWithoutRecord := Router.Group("generatingTemplate")
	var generatingTemplateApi = v1.ApiGroupApp.AdminApiGroup.GeneratingTemplateApi
	{
		generatingTemplateRouter.POST("createGeneratingTemplate", generatingTemplateApi.CreateGeneratingTemplate)             // Create generatingTemplate
		generatingTemplateRouter.DELETE("deleteGeneratingTemplate", generatingTemplateApi.DeleteGeneratingTemplate)           // Delete generatingTemplate
		generatingTemplateRouter.DELETE("deleteGeneratingTemplateByIds", generatingTemplateApi.DeleteGeneratingTemplateByIds) // Batch delete generatingTemplate
		generatingTemplateRouter.PUT("updateGeneratingTemplate", generatingTemplateApi.UpdateGeneratingTemplate)              // Update generatingTemplate
	}
	{
		generatingTemplateRouterWithoutRecord.GET("findGeneratingTemplate", generatingTemplateApi.FindGeneratingTemplate)       // Get generatingTemplate by ID
		generatingTemplateRouterWithoutRecord.GET("getGeneratingTemplateList", generatingTemplateApi.GetGeneratingTemplateList) // Get generatingTemplate list
	}
}
