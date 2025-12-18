package admin

import (
	"encoding/csv"
	"fmt"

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

type ContentBatchApi struct {
}

var contentBatchService = service.ServiceGroupApp.AdminServiceGroup.ContentBatchService

// CreateContentBatch Create contentBatch
// @Tags ContentBatch
// @Summary Create contentBatch
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body admin.ContentBatch true "Create contentBatch"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Created successfully"}"
// @Router /contentBatch/createContentBatch [post]
func (contentBatchApi *ContentBatchApi) CreateContentBatch(c *gin.Context) {
	var contentBatch admin.ContentBatch
	err := c.ShouldBindJSON(&contentBatch)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	contentBatch.CreatedBy = utils.GetUserID(c)

	if err := contentBatchService.CreateContentBatch(&contentBatch); err != nil {
		global.GVA_LOG.Error("Creation failed!", zap.Error(err))
		response.FailWithMessage("Creation failed", c)
	} else {
		response.OkWithMessage("Created successfully", c)
	}
}

// DeleteContentBatch Delete contentBatch
// @Tags ContentBatch
// @Summary Delete contentBatch
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body admin.ContentBatch true "Delete contentBatch"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Deleted successfully"}"
// @Router /contentBatch/deleteContentBatch [delete]
func (contentBatchApi *ContentBatchApi) DeleteContentBatch(c *gin.Context) {
	var contentBatch admin.ContentBatch
	err := c.ShouldBindJSON(&contentBatch)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	contentBatch.DeletedBy = utils.GetUserID(c)
	if err := contentBatchService.DeleteContentBatch(contentBatch); err != nil {
		global.GVA_LOG.Error("Deletion failed!", zap.Error(err))
		response.FailWithMessage("Deletion failed", c)
	} else {
		response.OkWithMessage("Deleted successfully", c)
	}
}

// DeleteContentBatchByIds Batch delete contentBatch
// @Tags ContentBatch
// @Summary Batch delete contentBatch
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.IdsReq true "Batch delete contentBatch"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Batch deletion successful"}"
// @Router /contentBatch/deleteContentBatchByIds [delete]
func (contentBatchApi *ContentBatchApi) DeleteContentBatchByIds(c *gin.Context) {
	var IDS request.IdsReq
	err := c.ShouldBindJSON(&IDS)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	deletedBy := utils.GetUserID(c)
	if err := contentBatchService.DeleteContentBatchByIds(IDS, deletedBy); err != nil {
		global.GVA_LOG.Error("Batch deletion failed!", zap.Error(err))
		response.FailWithMessage("Batch deletion failed", c)
	} else {
		response.OkWithMessage("Batch deletion successful", c)
	}
}

// UpdateContentBatch Update contentBatch
// @Tags ContentBatch
// @Summary Update contentBatch
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body admin.ContentBatch true "Update contentBatch"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Update successful"}"
// @Router /contentBatch/updateContentBatch [put]
func (contentBatchApi *ContentBatchApi) UpdateContentBatch(c *gin.Context) {
	var contentBatch admin.ContentBatch
	err := c.ShouldBindJSON(&contentBatch)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	contentBatch.UpdatedBy = utils.GetUserID(c)

	if err := contentBatchService.UpdateContentBatch(contentBatch); err != nil {
		global.GVA_LOG.Error("Update failed!", zap.Error(err))
		response.FailWithMessage("Update failed", c)
	} else {
		response.OkWithMessage("Update successful", c)
	}
}

// FindContentBatch Query contentBatch by ID
// @Tags ContentBatch
// @Summary Query contentBatch by ID
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query admin.ContentBatch true "Query contentBatch by ID"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Query successful"}"
// @Router /contentBatch/findContentBatch [get]
func (contentBatchApi *ContentBatchApi) FindContentBatch(c *gin.Context) {
	var contentBatch admin.ContentBatch
	err := c.ShouldBindQuery(&contentBatch)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if recontentBatch, err := contentBatchService.GetContentBatch(contentBatch.ID); err != nil {
		global.GVA_LOG.Error("Query failed!", zap.Error(err))
		response.FailWithMessage("Query failed", c)
	} else {
		response.OkWithData(gin.H{"recontentBatch": recontentBatch}, c)
	}
}

// GetContentBatchForSn
func (contentBatchApi *ContentBatchApi) FindContentBatchForSn(c *gin.Context) {
	var contentBatch admin.ContentBatch
	err := c.ShouldBindQuery(&contentBatch)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if recontentBatch, err := contentBatchService.GetContentBatchForSn(contentBatch.BatchSn); err != nil {
		global.GVA_LOG.Error("Query failed!", zap.Error(err))
		response.FailWithMessage("Query failed", c)
	} else {
		response.OkWithData(gin.H{"recontentBatch": recontentBatch}, c)
	}
}

// GetContentBatchList Page query contentBatch list
// @Tags ContentBatch
// @Summary Page query contentBatch list
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query adminReq.ContentBatchSearch true "Page query contentBatch list"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Query successful"}"
// @Router /contentBatch/getContentBatchList [get]
func (contentBatchApi *ContentBatchApi) GetContentBatchList(c *gin.Context) {
	var pageInfo adminReq.ContentBatchSearch
	err := c.ShouldBindQuery(&pageInfo)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if list, total, err := contentBatchService.GetContentBatchInfoList(utils.GetUserID(c), pageInfo); err != nil {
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

func (contentBatchApi *ContentBatchApi) CreateContentBatchUser(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if resp, err := contentBatchService.CreateContentBatchUser(utils.GetUserID(c), file); err != nil {
		global.GVA_LOG.Error("Creation failed!", zap.Error(err))
		response.FailWithMessage("Creation failed", c)
	} else {
		response.OkWithData(resp, c)
	}
}

func (contentBatchApi *ContentBatchApi) SubmitBatch(c *gin.Context) {
	var req adminReq.DefSN
	err := c.ShouldBindJSON(&req)
	if err != nil {
		fmt.Println("err33", err)
		response.FailWithMessage(err.Error(), c)
		return
	}
	if resp, err := contentBatchService.SubmitBatch(utils.GetUserID(c), req); err != nil {
		global.GVA_LOG.Error("Creation failed!", zap.Error(err))
		response.FailWithMessage("Creation failed", c)
	} else {
		response.OkWithData(resp, c)
	}
}

func (contentBatchApi *ContentBatchApi) Template(ctx *gin.Context) {
	ctx.Header("Content-Disposition", "attachment; filename=data.csv")
	ctx.Header("Content-Type", "text/csv; charset=utf-8")
	writer := csv.NewWriter(ctx.Writer)
	defer writer.Flush()
	writer.Write([]string{
		"Company name", "Company website", "Industry", "Location", "OwnerName", "OwnerInfo", "Insutruction", "Template Name",
	})
}
