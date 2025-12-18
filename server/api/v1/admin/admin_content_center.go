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

type ContentCenterApi struct {
}

var contentCenterService = service.ServiceGroupApp.AdminServiceGroup.ContentCenterService

// CreateContentCenter Creates a contentCenter table
// @Tags ContentCenter
// @Summary Creates a contentCenter table
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body admin.ContentCenter true "Create a contentCenter table"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Created successfully"}"
// @Router /contentCenter/createContentCenter [post]
func (contentCenterApi *ContentCenterApi) CreateContentCenter(c *gin.Context) {
	var contentCenter admin.ContentCenter
	err := c.ShouldBindJSON(&contentCenter)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if err := contentCenterService.CreateContentCenter(&contentCenter); err != nil {
		global.GVA_LOG.Error("Failed to create!", zap.Error(err))
		response.FailWithMessage("Creation failed", c)
	} else {
		response.OkWithMessage("Created successfully", c)
	}
}

func (contentCenterApi *ContentCenterApi) CreateContentCenterUser(c *gin.Context) {
	var contentCenter admin.ContentCenter
	err := c.ShouldBindJSON(&contentCenter)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	contentCenter.Uid = utils.GetUserID(c)
	if err := contentCenterService.CreateContentCenterUser(&contentCenter); err != nil {
		global.GVA_LOG.Error("Failed to create!", zap.Error(err))
		response.FailWithMessage("Creation failed", c)
	} else {
		response.OkWithMessage("Created successfully", c)
	}
}

// DeleteContentCenter Deletes a contentCenter table
// @Tags ContentCenter
// @Summary Deletes a contentCenter table
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body admin.ContentCenter true "Delete a contentCenter table"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Deleted successfully"}"
// @Router /contentCenter/deleteContentCenter [delete]
func (contentCenterApi *ContentCenterApi) DeleteContentCenter(c *gin.Context) {
	var contentCenter admin.ContentCenter
	err := c.ShouldBindJSON(&contentCenter)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := contentCenterService.DeleteContentCenter(contentCenter); err != nil {
		global.GVA_LOG.Error("Failed to delete!", zap.Error(err))
		response.FailWithMessage("Deletion failed", c)
	} else {
		response.OkWithMessage("Deleted successfully", c)
	}
}

// DeleteContentCenterByIds Batch delete contentCenter table
// @Tags ContentCenter
// @Summary Batch delete contentCenter table
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.IdsReq true "Batch delete contentCenter table"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Batch delete succeeded"}"
// @Router /contentCenter/deleteContentCenterByIds [delete]
func (contentCenterApi *ContentCenterApi) DeleteContentCenterByIds(c *gin.Context) {
	var IDS request.IdsReq
	err := c.ShouldBindJSON(&IDS)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := contentCenterService.DeleteContentCenterByIds(IDS); err != nil {
		global.GVA_LOG.Error("Batch delete failed!", zap.Error(err))
		response.FailWithMessage("Batch delete failed", c)
	} else {
		response.OkWithMessage("Batch delete succeeded", c)
	}
}

// UpdateContentCenter Updates a contentCenter table
// @Tags ContentCenter
// @Summary Updates a contentCenter table
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body admin.ContentCenter true "Update a contentCenter table"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Update succeeded"}"
// @Router /contentCenter/updateContentCenter [put]
func (contentCenterApi *ContentCenterApi) UpdateContentCenter(c *gin.Context) {
	var contentCenter admin.ContentCenter
	err := c.ShouldBindJSON(&contentCenter)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if err := contentCenterService.UpdateContentCenter(contentCenter); err != nil {
		global.GVA_LOG.Error("Update failed!", zap.Error(err))
		response.FailWithMessage("Update failed", c)
	} else {
		response.OkWithMessage("Update succeeded", c)
	}
}

// FindContentCenter Queries a contentCenter table by id
// @Tags ContentCenter
// @Summary Queries a contentCenter table by id
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query admin.ContentCenter true "Queries a contentCenter table by id"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Query succeeded"}"
// @Router /contentCenter/findContentCenter [get]
func (contentCenterApi *ContentCenterApi) FindContentCenter(c *gin.Context) {
	var contentCenter admin.ContentCenter
	err := c.ShouldBindQuery(&contentCenter)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if recontentCenter, err := contentCenterService.GetContentCenter(contentCenter.ID); err != nil {
		global.GVA_LOG.Error("Query failed!", zap.Error(err))
		response.FailWithMessage("Query failed", c)
	} else {
		response.OkWithData(gin.H{"recontentCenter": recontentCenter}, c)
	}
}

// GetContentCenterList Paged fetching of a contentCenter table list
// @Tags ContentCenter
// @Summary Paged fetching of a contentCenter table list
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query adminReq.ContentCenterSearch true "Paged fetching of a contentCenter table list"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Fetched successfully"}"
// @Router /contentCenter/getContentCenterList [get]
func (contentCenterApi *ContentCenterApi) GetContentCenterList(c *gin.Context) {
	var pageInfo adminReq.ContentCenterSearch
	err := c.ShouldBindQuery(&pageInfo)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if list, total, err := contentCenterService.GetContentCenterInfoList(pageInfo); err != nil {
		global.GVA_LOG.Error("Fetch failed!", zap.Error(err))
		response.FailWithMessage("Fetch failed", c)
	} else {
		response.OkWithDetailed(response.PageResult{
			List:     list,
			Total:    total,
			Page:     pageInfo.Page,
			PageSize: pageInfo.PageSize,
		}, "Fetched successfully", c)
	}
}

func (contentCenterApi *ContentCenterApi) GetContentCenterInfoListUser(c *gin.Context) {
	var pageInfo adminReq.ContentCenterSearch
	err := c.ShouldBindQuery(&pageInfo)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if list, total, batchCount, err := contentCenterService.GetContentCenterInfoListUser(utils.GetUserID(c), pageInfo); err != nil {
		global.GVA_LOG.Error("Fetch failed!", zap.Error(err))
		response.FailWithMessage("Fetch failed", c)
	} else {
		response.OkWithDetailed(gin.H{
			"list":       list,
			"total":      total,
			"page":       pageInfo.Page,
			"pageSize":   pageInfo.PageSize,
			"batchCount": batchCount,
		},
			"Fetched successfully", c)
	}
}

func (contentCenterApi *ContentCenterApi) ExportCSV(c *gin.Context) {
	var pageInfo adminReq.ContentCenterSearch
	err := c.ShouldBindQuery(&pageInfo)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := contentCenterService.ExportCSV(utils.GetUserID(c), pageInfo, c); err != nil {
		global.GVA_LOG.Error("Fetch failed!", zap.Error(err))
		response.FailWithMessage("Fetch failed", c)
	}
}

func (contentCenterApi *ContentCenterApi) ApplyToAll(c *gin.Context) {
	var contentCenter admin.ContentCenter
	err := c.ShouldBindJSON(&contentCenter)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if err := contentCenterService.ApplyToAll(contentCenter); err != nil {
		global.GVA_LOG.Error("Update failed!", zap.Error(err))
		response.FailWithMessage("Update failed", c)
	} else {
		response.OkWithMessage("Update succeeded", c)
	}
}
