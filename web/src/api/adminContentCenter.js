import service from '@/utils/request'
import serviceDownload from '@/utils/requestDownload'


// @Tags ContentCenter
// @Summary Create contentCenter table
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body model.ContentCenter true "Create contentCenter table"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Creation successful"}"
// @Router /contentCenter/createContentCenter [post]
export const createContentCenter = (data) => {
  return service({
    url: '/contentCenter/createContentCenter',
    method: 'post',
    data
  })
}

// @Tags ContentCenter
// @Summary Delete contentCenter table
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body model.ContentCenter true "Delete contentCenter table"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Deletion successful"}"
// @Router /contentCenter/deleteContentCenter [delete]
export const deleteContentCenter = (data) => {
  return service({
    url: '/contentCenter/deleteContentCenter',
    method: 'delete',
    data
  })
}

// @Tags ContentCenter
// @Summary Batch delete contentCenter table
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.IdsReq true "Batch delete contentCenter table"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Deletion successful"}"
// @Router /contentCenter/deleteContentCenterByIds [delete]
export const deleteContentCenterByIds = (data) => {
  return service({
    url: '/contentCenter/deleteContentCenterByIds',
    method: 'delete',
    data
  })
}

// @Tags ContentCenter
// @Summary Update contentCenter table
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body model.ContentCenter true "Update contentCenter table"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Update successful"}"
// @Router /contentCenter/updateContentCenter [put]
export const updateContentCenter = (data) => {
  return service({
    url: '/contentCenter/updateContentCenter',
    method: 'put',
    data
  })
}

export const applyToAllBatch = (data) => {
  return service({
    url: '/contentCenter/applyToAll',
    method: 'POST',
    data
  })
}

// @Tags ContentCenter
// @Summary Find contentCenter table by id
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query model.ContentCenter true "Find contentCenter table by id"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Query successful"}"
// @Router /contentCenter/findContentCenter [get]
export const findContentCenter = (params) => {
  return service({
    url: '/contentCenter/findContentCenter',
    method: 'get',
    params
  })
}

// @Tags ContentCenter
// @Summary Get contentCenter table list by page
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query request.PageInfo true "Get contentCenter table list by page"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Retrieval successful"}"
// @Router /contentCenter/getContentCenterList [get]
export const getContentCenterList = (params) => {
  return service({
    url: '/contentCenter/getContentCenterList',
    method: 'get',
    params
  })
}

export const getContentCenterListUser = (params, donNotShowLoading = false) => {
  return service({
    url: '/contentCenter/getContentCenterListUser',
    method: 'get',
    donNotShowLoading: donNotShowLoading,
    params
  })
}

export const createContentCenterUser = (data) => {
  return service({
    url: '/contentCenter/createContentCenterUser',
    method: 'post',
    data
  })
}

export const exportCSV = (params) => {
  return serviceDownload({
    url: '/contentCenter/exportCSV',
    method: 'get',
    params
  })
}