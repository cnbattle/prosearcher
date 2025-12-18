import service from '@/utils/request'

// @Tags StyleLibrary
// @Summary Create styleLibrary table
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body model.StyleLibrary true "Create styleLibrary table"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Creation successful"}"
// @Router /styleLibrary/createStyleLibrary [post]
export const createStyleLibrary = (data) => {
  return service({
    url: '/styleLibrary/createStyleLibrary',
    method: 'post',
    data
  })
}

// @Tags StyleLibrary
// @Summary Delete styleLibrary table
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body model.StyleLibrary true "Delete styleLibrary table"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Deletion successful"}"
// @Router /styleLibrary/deleteStyleLibrary [delete]
export const deleteStyleLibrary = (data) => {
  return service({
    url: '/styleLibrary/deleteStyleLibrary',
    method: 'delete',
    data
  })
}

// @Tags StyleLibrary
// @Summary Batch delete styleLibrary table
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.IdsReq true "Batch delete styleLibrary table"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Deletion successful"}"
// @Router /styleLibrary/deleteStyleLibraryByIds [delete]
export const deleteStyleLibraryByIds = (data) => {
  return service({
    url: '/styleLibrary/deleteStyleLibraryByIds',
    method: 'delete',
    data
  })
}

// @Tags StyleLibrary
// @Summary Update styleLibrary table
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body model.StyleLibrary true "Update styleLibrary table"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Update successful"}"
// @Router /styleLibrary/updateStyleLibrary [put]
export const updateStyleLibrary = (data) => {
  return service({
    url: '/styleLibrary/updateStyleLibrary',
    method: 'put',
    data
  })
}

// @Tags StyleLibrary
// @Summary Find styleLibrary table by id
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query model.StyleLibrary true "Find styleLibrary table by id"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Query successful"}"
// @Router /styleLibrary/findStyleLibrary [get]
export const findStyleLibrary = (params) => {
  return service({
    url: '/styleLibrary/findStyleLibrary',
    method: 'get',
    params
  })
}

// @Tags StyleLibrary
// @Summary Get styleLibrary table list by page
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query request.PageInfo true "Get styleLibrary table list by page"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Retrieval successful"}"
// @Router /styleLibrary/getStyleLibraryList [get]
export const getStyleLibraryList = (params) => {
  return service({
    url: '/styleLibrary/getStyleLibraryList',
    method: 'get',
    params
  })
}

// User queries their own and system's style list
export const getStyleLibraryListForUser = (params) => {
  return service({
    url: '/styleLibrary/getStyleLibraryListForUser',
    method: 'get',
    params
  })
}
