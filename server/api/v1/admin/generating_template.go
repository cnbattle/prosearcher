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

type GeneratingTemplateApi struct {
}

var generatingTemplateService = service.ServiceGroupApp.AdminServiceGroup.GeneratingTemplateService

// CreateGeneratingTemplate creates a record in the generatingTemplate table.
// @Tags GeneratingTemplate
// @Summary Create a record in the generatingTemplate table
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body admin.GeneratingTemplate true "Create a record in the generatingTemplate table"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Created successfully"}"
// @Router /generatingTemplate/createGeneratingTemplate [post]
func (generatingTemplateApi *GeneratingTemplateApi) CreateGeneratingTemplate(c *gin.Context) {
	var generatingTemplate admin.GeneratingTemplate
	err := c.ShouldBindJSON(&generatingTemplate)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	generatingTemplate.Uid = utils.GetUserID(c)
	if err := generatingTemplateService.CreateGeneratingTemplate(&generatingTemplate); err != nil {
		global.GVA_LOG.Error("Creation failed!", zap.Error(err))
		response.FailWithMessage("Creation failed", c)
	} else {
		response.OkWithMessage("Created successfully", c)
	}
}

// DeleteGeneratingTemplate Delete generatingTemplate
// @Tags GeneratingTemplate
// @Summary Delete generatingTemplate
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body admin.GeneratingTemplate true "Delete generatingTemplate"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Deleted successfully"}"
// @Router /generatingTemplate/deleteGeneratingTemplate [delete]
func (generatingTemplateApi *GeneratingTemplateApi) DeleteGeneratingTemplate(c *gin.Context) {
	var generatingTemplate admin.GeneratingTemplate
	err := c.ShouldBindJSON(&generatingTemplate)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := generatingTemplateService.DeleteGeneratingTemplate(generatingTemplate); err != nil {
		global.GVA_LOG.Error("Deletion failed!", zap.Error(err))
		response.FailWithMessage("Deletion failed", c)
	} else {
		response.OkWithMessage("Deleted successfully", c)
	}
}

// DeleteGeneratingTemplateByIds Batch delete generatingTemplate
// @Tags GeneratingTemplate
// @Summary Batch delete generatingTemplate
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.IdsReq true "Batch delete generatingTemplate"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Batch deletion successful"}"
// @Router /generatingTemplate/deleteGeneratingTemplateByIds [delete]
func (generatingTemplateApi *GeneratingTemplateApi) DeleteGeneratingTemplateByIds(c *gin.Context) {
	var IDS request.IdsReq
	err := c.ShouldBindJSON(&IDS)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := generatingTemplateService.DeleteGeneratingTemplateByIds(IDS); err != nil {
		global.GVA_LOG.Error("Batch deletion failed!", zap.Error(err))
		response.FailWithMessage("Batch deletion failed", c)
	} else {
		response.OkWithMessage("Batch deletion successful", c)
	}
}

// UpdateGeneratingTemplate Update generatingTemplate
// @Tags GeneratingTemplate
// @Summary Update generatingTemplate
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body admin.GeneratingTemplate true "Update generatingTemplate"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Update successful"}"
// @Router /generatingTemplate/updateGeneratingTemplate [put]
func (generatingTemplateApi *GeneratingTemplateApi) UpdateGeneratingTemplate(c *gin.Context) {
	var generatingTemplate admin.GeneratingTemplate
	err := c.ShouldBindJSON(&generatingTemplate)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if err := generatingTemplateService.UpdateGeneratingTemplate(generatingTemplate); err != nil {
		global.GVA_LOG.Error("Update failed!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
	} else {
		response.OkWithMessage("Update successful", c)
	}
}

// FindGeneratingTemplate queries the generatingTemplate table by ID.
// @Tags GeneratingTemplate
// @Summary Query the generatingTemplate table by ID
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query admin.GeneratingTemplate true "Query the generatingTemplate table by ID"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Query successful"}"
// @Router /generatingTemplate/findGeneratingTemplate [get]
func (generatingTemplateApi *GeneratingTemplateApi) FindGeneratingTemplate(c *gin.Context) {
	var generatingTemplate admin.GeneratingTemplate
	err := c.ShouldBindQuery(&generatingTemplate)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if regeneratingTemplate, err := generatingTemplateService.GetGeneratingTemplate(generatingTemplate.ID); err != nil {
		global.GVA_LOG.Error("Query failed!", zap.Error(err))
		response.FailWithMessage("Query failed", c)
	} else {
		response.OkWithData(gin.H{"regeneratingTemplate": regeneratingTemplate}, c)
	}
}

// GetGeneratingTemplateList paginates and queries the list of the generatingTemplate table.
// @Tags GeneratingTemplate
// @Summary Paginate and query the list of the generatingTemplate table
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query adminReq.GeneratingTemplateSearch true "Paginate and query the list of the generatingTemplate table"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Query successful"}"
// @Router /generatingTemplate/getGeneratingTemplateList [get]
func (generatingTemplateApi *GeneratingTemplateApi) GetGeneratingTemplateList(c *gin.Context) {
	var pageInfo adminReq.GeneratingTemplateSearch
	err := c.ShouldBindQuery(&pageInfo)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if list, total, err := generatingTemplateService.GetGeneratingTemplateInfoList(utils.GetUserID(c), pageInfo); err != nil {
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
