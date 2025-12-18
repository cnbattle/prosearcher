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

type StyleLibraryApi struct {
}

var styleLibraryService = service.ServiceGroupApp.AdminServiceGroup.StyleLibraryService

// CreateStyleLibrary Create styleLibrary table
// @Tags StyleLibrary
// @Summary Create styleLibrary table
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body admin.StyleLibrary true "Create styleLibrary table"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Created successfully"}"
// @Router /styleLibrary/createStyleLibrary [post]
func (styleLibraryApi *StyleLibraryApi) CreateStyleLibrary(c *gin.Context) {
	var styleLibrary admin.StyleLibrary
	err := c.ShouldBindJSON(&styleLibrary)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if err := styleLibraryService.CreateStyleLibrary(&styleLibrary); err != nil {
		global.GVA_LOG.Error("Create failed!", zap.Error(err))
		response.FailWithMessage("Create failed", c)
	} else {
		response.OkWithMessage("Created successfully", c)
	}
}

// DeleteStyleLibrary Delete styleLibrary table
// @Tags StyleLibrary
// @Summary Delete styleLibrary table
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body admin.StyleLibrary true "Delete styleLibrary table"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Deleted successfully"}"
// @Router /styleLibrary/deleteStyleLibrary [delete]
func (styleLibraryApi *StyleLibraryApi) DeleteStyleLibrary(c *gin.Context) {
	var styleLibrary admin.StyleLibrary
	err := c.ShouldBindJSON(&styleLibrary)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := styleLibraryService.DeleteStyleLibrary(styleLibrary); err != nil {
		global.GVA_LOG.Error("Delete failed!", zap.Error(err))
		response.FailWithMessage("Delete failed", c)
	} else {
		response.OkWithMessage("Deleted successfully", c)
	}
}

// DeleteStyleLibraryByIds Batch delete styleLibrary table
// @Tags StyleLibrary
// @Summary Batch delete styleLibrary table
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.IdsReq true "Batch delete styleLibrary table"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Batch deleted successfully"}"
// @Router /styleLibrary/deleteStyleLibraryByIds [delete]
func (styleLibraryApi *StyleLibraryApi) DeleteStyleLibraryByIds(c *gin.Context) {
	var IDS request.IdsReq
	err := c.ShouldBindJSON(&IDS)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := styleLibraryService.DeleteStyleLibraryByIds(IDS); err != nil {
		global.GVA_LOG.Error("Batch delete failed!", zap.Error(err))
		response.FailWithMessage("Batch delete failed", c)
	} else {
		response.OkWithMessage("Batch deleted successfully", c)
	}
}

// UpdateStyleLibrary Update styleLibrary table
// @Tags StyleLibrary
// @Summary Update styleLibrary table
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body admin.StyleLibrary true "Update styleLibrary table"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Updated successfully"}"
// @Router /styleLibrary/updateStyleLibrary [put]
func (styleLibraryApi *StyleLibraryApi) UpdateStyleLibrary(c *gin.Context) {
	var styleLibrary admin.StyleLibrary
	err := c.ShouldBindJSON(&styleLibrary)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if err := styleLibraryService.UpdateStyleLibrary(styleLibrary); err != nil {
		global.GVA_LOG.Error("Update failed!", zap.Error(err))
		response.FailWithMessage("Update failed", c)
	} else {
		response.OkWithMessage("Updated successfully", c)
	}
}

// FindStyleLibrary Query styleLibrary table by id
// @Tags StyleLibrary
// @Summary Query styleLibrary table by id
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query admin.StyleLibrary true "Query styleLibrary table by id"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Query successfully"}"
// @Router /styleLibrary/findStyleLibrary [get]
func (styleLibraryApi *StyleLibraryApi) FindStyleLibrary(c *gin.Context) {
	var styleLibrary admin.StyleLibrary
	err := c.ShouldBindQuery(&styleLibrary)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if restyleLibrary, err := styleLibraryService.GetStyleLibrary(styleLibrary.ID); err != nil {
		global.GVA_LOG.Error("Query failed!", zap.Error(err))
		response.FailWithMessage("Query failed", c)
	} else {
		response.OkWithData(gin.H{"restyleLibrary": restyleLibrary}, c)
	}
}

// GetStyleLibraryList Get paged list of styleLibrary table
// @Tags StyleLibrary
// @Summary Get paged list of styleLibrary table
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query adminReq.StyleLibrarySearch true "Get paged list of styleLibrary table"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Get successfully"}"
// @Router /styleLibrary/getStyleLibraryList [get]
func (styleLibraryApi *StyleLibraryApi) GetStyleLibraryList(c *gin.Context) {
	var pageInfo adminReq.StyleLibrarySearch
	err := c.ShouldBindQuery(&pageInfo)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if list, total, err := styleLibraryService.GetStyleLibraryInfoList(pageInfo); err != nil {
		global.GVA_LOG.Error("Get failed!", zap.Error(err))
		response.FailWithMessage("Get failed", c)
	} else {
		response.OkWithDetailed(response.PageResult{
			List:     list,
			Total:    total,
			Page:     pageInfo.Page,
			PageSize: pageInfo.PageSize,
		}, "Get successfully", c)
	}
}

// GetStyleLibraryListForUser Get style list for user
func (styleLibraryApi *StyleLibraryApi) GetStyleLibraryListForUser(c *gin.Context) {
	var pageInfo adminReq.StyleLibrarySearch
	err := c.ShouldBindQuery(&pageInfo)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if list, total, err := styleLibraryService.GetStyleLibraryInfoListForUser(utils.GetUserID(c), pageInfo); err != nil {
		global.GVA_LOG.Error("Get failed!", zap.Error(err))
		response.FailWithMessage("Get failed", c)
	} else {
		response.OkWithDetailed(response.PageResult{
			List:     list,
			Total:    total,
			Page:     pageInfo.Page,
			PageSize: pageInfo.PageSize,
		}, "Get successfully", c)
	}
}
