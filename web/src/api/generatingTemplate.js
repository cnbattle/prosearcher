import service from '@/utils/request'

// @Tags GeneratingTemplate
// @Summary Create generatingTemplate表
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body model.GeneratingTemplate true "Create generatingTemplate表"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Created successfully"}"
// @Router /generatingTemplate/createGeneratingTemplate [post]
export const createGeneratingTemplate = (data) => {
  return service({
    url: '/generatingTemplate/createGeneratingTemplate',
    method: 'post',
    data
  })
}

// @Tags GeneratingTemplate
// @Summary Delete generatingTemplate表
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body model.GeneratingTemplate true "Delete generatingTemplate表"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Deleted successfully"}"
// @Router /generatingTemplate/deleteGeneratingTemplate [delete]
export const deleteGeneratingTemplate = (data) => {
  return service({
    url: '/generatingTemplate/deleteGeneratingTemplate',
    method: 'delete',
    data
  })
}

// @Tags GeneratingTemplate
// @Summary Batch delete generatingTemplate表
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.IdsReq true "Batch delete generatingTemplate表"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Deleted successfully"}"
// @Router /generatingTemplate/deleteGeneratingTemplate [delete]
export const deleteGeneratingTemplateByIds = (data) => {
  return service({
    url: '/generatingTemplate/deleteGeneratingTemplateByIds',
    method: 'delete',
    data
  })
}

// @Tags GeneratingTemplate
// @Summary Update generatingTemplate表
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body model.GeneratingTemplate true "Update generatingTemplate表"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Update successful"}"
// @Router /generatingTemplate/updateGeneratingTemplate [put]
export const updateGeneratingTemplate = (data) => {
  return service({
    url: '/generatingTemplate/updateGeneratingTemplate',
    method: 'put',
    data
  })
}

// @Tags GeneratingTemplate
// @Summary Query generatingTemplate表 by ID
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query model.GeneratingTemplate true "Query generatingTemplate表 by ID"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Query successful"}"
// @Router /generatingTemplate/findGeneratingTemplate [get]
export const findGeneratingTemplate = (params) => {
  return service({
    url: '/generatingTemplate/findGeneratingTemplate',
    method: 'get',
    params
  })
}

// @Tags GeneratingTemplate
// @Summary Page query generatingTemplate表 list
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query request.PageInfo true "Page query generatingTemplate表 list"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Query successful"}"
// @Router /generatingTemplate/getGeneratingTemplateList [get]
export const getGeneratingTemplateList = (params) => {
  return service({
    url: '/generatingTemplate/getGeneratingTemplateList',
    method: 'get',
    params
  })
}