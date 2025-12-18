package admin

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/admin"
	adminReq "github.com/flipped-aurora/gin-vue-admin/server/model/admin/request"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/request"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	"github.com/flipped-aurora/gin-vue-admin/server/service"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type AiRequestLogApi struct {
}

var aiRequestLogService = service.ServiceGroupApp.AdminServiceGroup.AiRequestLogService

// CreateAiRequestLog Create aiRequestLog
// @Tags AiRequestLog
// @Summary Create aiRequestLog
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body admin.AiRequestLog true "Create aiRequestLog"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Created successfully"}"
// @Router /aiRequestLog/createAiRequestLog [post]
func (aiRequestLogApi *AiRequestLogApi) CreateAiRequestLog(c *gin.Context) {
	var aiRequestLog admin.AiRequestLog
	err := c.ShouldBindJSON(&aiRequestLog)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if err := aiRequestLogService.CreateAiRequestLog(&aiRequestLog); err != nil {
		global.GVA_LOG.Error("Creation failed!", zap.Error(err))
		response.FailWithMessage("Creation failed", c)
	} else {
		response.OkWithMessage("Created successfully", c)
	}
}

// DeleteAiRequestLog Delete aiRequestLog
// @Tags AiRequestLog
// @Summary Delete aiRequestLog
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body admin.AiRequestLog true "Delete aiRequestLog"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Deleted successfully"}"
// @Router /aiRequestLog/deleteAiRequestLog [delete]
func (aiRequestLogApi *AiRequestLogApi) DeleteAiRequestLog(c *gin.Context) {
	var aiRequestLog admin.AiRequestLog
	err := c.ShouldBindJSON(&aiRequestLog)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := aiRequestLogService.DeleteAiRequestLog(aiRequestLog); err != nil {
		global.GVA_LOG.Error("Deletion failed!", zap.Error(err))
		response.FailWithMessage("Deletion failed", c)
	} else {
		response.OkWithMessage("Deleted successfully", c)
	}
}

// DeleteAiRequestLogByIds Batch delete aiRequestLog
// @Tags AiRequestLog
// @Summary Batch delete aiRequestLog
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.IdsReq true "Batch delete aiRequestLog"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Batch deletion successful"}"
// @Router /aiRequestLog/deleteAiRequestLogByIds [delete]
func (aiRequestLogApi *AiRequestLogApi) DeleteAiRequestLogByIds(c *gin.Context) {
	var IDS request.IdsReq
	err := c.ShouldBindJSON(&IDS)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := aiRequestLogService.DeleteAiRequestLogByIds(IDS); err != nil {
		global.GVA_LOG.Error("Batch deletion failed!", zap.Error(err))
		response.FailWithMessage("Batch deletion failed", c)
	} else {
		response.OkWithMessage("Batch deletion successful", c)
	}
}

// UpdateAiRequestLog Update aiRequestLog
// @Tags AiRequestLog
// @Summary Update aiRequestLog
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body admin.AiRequestLog true "Update aiRequestLog"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Update successful"}"
// @Router /aiRequestLog/updateAiRequestLog [put]
func (aiRequestLogApi *AiRequestLogApi) UpdateAiRequestLog(c *gin.Context) {
	var aiRequestLog admin.AiRequestLog
	err := c.ShouldBindJSON(&aiRequestLog)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if err := aiRequestLogService.UpdateAiRequestLog(aiRequestLog); err != nil {
		global.GVA_LOG.Error("Update failed!", zap.Error(err))
		response.FailWithMessage("Update failed", c)
	} else {
		response.OkWithMessage("Update successful", c)
	}
}

// FindAiRequestLog Query aiRequestLog by ID
// @Tags AiRequestLog
// @Summary Query aiRequestLog by ID
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query admin.AiRequestLog true "Query aiRequestLog by ID"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Query successful"}"
// @Router /aiRequestLog/findAiRequestLog [get]
func (aiRequestLogApi *AiRequestLogApi) FindAiRequestLog(c *gin.Context) {
	var aiRequestLog admin.AiRequestLog
	err := c.ShouldBindQuery(&aiRequestLog)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if reaiRequestLog, err := aiRequestLogService.GetAiRequestLog(aiRequestLog.ID); err != nil {
		global.GVA_LOG.Error("Query failed!", zap.Error(err))
		response.FailWithMessage("Query failed", c)
	} else {
		response.OkWithData(gin.H{"reaiRequestLog": reaiRequestLog}, c)
	}
}

// GetAiRequestLogList Page query aiRequestLog list
// @Tags AiRequestLog
// @Summary Page query aiRequestLog list
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query adminReq.AiRequestLogSearch true "Page query aiRequestLog list"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Query successful"}"
// @Router /aiRequestLog/getAiRequestLogList [get]
func (aiRequestLogApi *AiRequestLogApi) GetAiRequestLogList(c *gin.Context) {
	var pageInfo adminReq.AiRequestLogSearch
	err := c.ShouldBindQuery(&pageInfo)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if list, total, err := aiRequestLogService.GetAiRequestLogInfoList(utils.GetUserID(c), pageInfo); err != nil {
		global.GVA_LOG.Error("Query failed!", zap.Error(err))
		response.FailWithMessage("Query failed", c)
	} else {
		response.OkWithDetailed(response.PageResult{
			List:     list,
			Total:    total,
			Page:     pageInfo.Page,
			PageSize: pageInfo.PageSize,
		}, "Query successful", c)
	}
}
