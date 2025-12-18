package admin

import (
	v1 "github.com/flipped-aurora/gin-vue-admin/server/api/v1"
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/gin-gonic/gin"
)

type AiRouter struct {
}

func (s *AiRouter) InitAiRouter(Router *gin.RouterGroup) {
	aiRouter := Router.Group("ai").Use(middleware.OperationRecord())
	var aiApi = v1.ApiGroupApp.AdminApiGroup.AiApi
	{
		aiRouter.POST("pplx", aiApi.Perplexityai)
		aiRouter.POST("analyzeText", aiApi.AnalyzeText)
		aiRouter.POST("highlights", aiApi.Highlights)
		aiRouter.POST("genMessage", aiApi.GenMessage)
	}

}
