package admin

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	adminReq "github.com/flipped-aurora/gin-vue-admin/server/model/admin/request"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	"github.com/flipped-aurora/gin-vue-admin/server/service"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type AiApi struct {
}

var aiService = service.ServiceGroupApp.AdminServiceGroup.AiService

// Perplexityai Call Perplexity AI
// @Tags Ai
// @Summary Call Perplexity AI
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body adminReq.PPLXParams true "Perplexity AI Parameters"
// @Success 200 {object} response.Response{data=interface{}} "Success"
// @Router /ai/perplexityai [post]
func (AiApi *AiApi) Perplexityai(c *gin.Context) {
	var req adminReq.PPLXParams
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if resp, err := aiService.Perplexityai(utils.GetUserID(c), req); err != nil {
		global.GVA_LOG.Error("Create failed!", zap.Error(err))
		response.FailWithMessage("Create failed", c)
	} else {
		response.OkWithData(resp, c)
	}
}

// AnalyzeText
func (AiApi *AiApi) AnalyzeText(c *gin.Context) {
	var req adminReq.PPLXParams
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if resp, err := aiService.AnalyzeText(utils.GetUserID(c), req); err != nil {
		global.GVA_LOG.Error("Create failed!", zap.Error(err))
		response.FailWithMessage("Create failed", c)
	} else {
		response.OkWithData(resp, c)
	}
}

func (AiApi *AiApi) Highlights(c *gin.Context) {
	var req adminReq.PPLXParams
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if resp, err := aiService.Highlights(utils.GetUserID(c), req); err != nil {
		global.GVA_LOG.Error("Create failed!", zap.Error(err))
		response.FailWithMessage("Create failed", c)
	} else {
		response.OkWithData(resp, c)
	}
}

func (AiApi *AiApi) GenMessage(c *gin.Context) {
	var req adminReq.GenMessageParams
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if resp, err := aiService.GenMessage(utils.GetUserID(c), req); err != nil {
		global.GVA_LOG.Error("Fail", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
	} else {
		response.OkWithData(resp, c)
	}
}
