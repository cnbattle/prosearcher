import service from '@/utils/request'

// @Tags AiRequestLog
// @Summary Create aiRequestLog
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body model.AiRequestLog true "Create aiRequestLog"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Created successfully"}"
// @Router /aiRequestLog/createAiRequestLog [post]
export const createAiRequestLog = (data) => {
  return service({
    url: '/aiRequestLog/createAiRequestLog',
    method: 'post',
    data
  })
}

// @Tags AiRequestLog
// @Summary Delete aiRequestLog
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body model.AiRequestLog true "Delete aiRequestLog"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Deleted successfully"}"
// @Router /aiRequestLog/deleteAiRequestLog [delete]
export const deleteAiRequestLog = (data) => {
  return service({
    url: '/aiRequestLog/deleteAiRequestLog',
    method: 'delete',
    data
  })
}

// @Tags AiRequestLog
// @Summary Batch delete aiRequestLog
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.IdsReq true "Batch delete aiRequestLog"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Deleted successfully"}"
// @Router /aiRequestLog/deleteAiRequestLog [delete]
export const deleteAiRequestLogByIds = (data) => {
  return service({
    url: '/aiRequestLog/deleteAiRequestLogByIds',
    method: 'delete',
    data
  })
}

// @Tags AiRequestLog
// @Summary Update aiRequestLog
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body model.AiRequestLog true "Update aiRequestLog"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Update successful"}"
// @Router /aiRequestLog/updateAiRequestLog [put]
export const updateAiRequestLog = (data) => {
  return service({
    url: '/aiRequestLog/updateAiRequestLog',
    method: 'put',
    data
  })
}

// @Tags AiRequestLog
// @Summary Query aiRequestLog by ID
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query model.AiRequestLog true "Query aiRequestLog by ID"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Query successful"}"
// @Router /aiRequestLog/findAiRequestLog [get]
export const findAiRequestLog = (params) => {
  return service({
    url: '/aiRequestLog/findAiRequestLog',
    method: 'get',
    params
  })
}

// @Tags AiRequestLog
// @Summary Page query aiRequestLog list
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query request.PageInfo true "Page query aiRequestLog list"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Query successful"}"
// @Router /aiRequestLog/getAiRequestLogList [get]
export const getAiRequestLogList = (params) => {
  return service({
    url: '/aiRequestLog/getAiRequestLogList',
    method: 'get',
    params
  })
}