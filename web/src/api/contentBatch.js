import service from '@/utils/request'
import serviceFile from '@/utils/requestFile'
import serviceDownload from '@/utils/requestDownload'

// @Tags ContentBatch
// @Summary Create contentBatch
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body model.ContentBatch true "Create contentBatch"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Created successfully"}"
// @Router /contentBatch/createContentBatch [post]
export const createContentBatch = (data) => {
  return service({
    url: '/contentBatch/createContentBatch',
    method: 'post',
    data
  })
}

// @Tags ContentBatch
// @Summary Delete contentBatch
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body model.ContentBatch true "Delete contentBatch"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Deleted successfully"}"
// @Router /contentBatch/deleteContentBatch [delete]
export const deleteContentBatch = (data) => {
  return service({
    url: '/contentBatch/deleteContentBatch',
    method: 'delete',
    data
  })
}

// @Tags ContentBatch
// @Summary Batch delete contentBatch
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.IdsReq true "Batch delete contentBatch"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Deleted successfully"}"
// @Router /contentBatch/deleteContentBatch [delete]
export const deleteContentBatchByIds = (data) => {
  return service({
    url: '/contentBatch/deleteContentBatchByIds',
    method: 'delete',
    data
  })
}

// @Tags ContentBatch
// @Summary Update contentBatch
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body model.ContentBatch true "Update contentBatch"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Update successful"}"
// @Router /contentBatch/updateContentBatch [put]
export const updateContentBatch = (data) => {
  return service({
    url: '/contentBatch/updateContentBatch',
    method: 'put',
    data
  })
}

// @Tags ContentBatch
// @Summary Query contentBatch by ID
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query model.ContentBatch true "Query contentBatch by ID"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Query successful"}"
// @Router /contentBatch/findContentBatch [get]
export const findContentBatch = (params) => {
  return service({
    url: '/contentBatch/findContentBatch',
    method: 'get',
    params
  })
}


export const findContentBatchForSn = (params) => {
  return service({
    url: '/contentBatch/findContentBatchForSn',
    method: 'get',
    params
  })
}

// @Tags ContentBatch
// @Summary Page query contentBatch list
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query request.PageInfo true "Page query contentBatch list"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Query successful"}"
// @Router /contentBatch/getContentBatchList [get]
export const getContentBatchList = (params) => {
  return service({
    url: '/contentBatch/getContentBatchList',
    method: 'get',
    params
  })
}

export const createContentBatchUser = (data) => {
  return serviceFile({
    url: '/contentBatch/createContentBatchUser',
    method: 'post',
    data
  })
}

export const submitBatch = (data) => {
  return service({
    url: '/contentBatch/submitBatch',
    method: 'post',
    data
  })
}

export const downloadTemplate = (data) => {
  return serviceDownload({
    url: '/contentBatch/template',
    method: 'get',
    data
  })
}