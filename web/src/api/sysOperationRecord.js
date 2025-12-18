import service from '@/utils/request'

// @Tags SysOperationRecord
// @Summary Delete SysOperationRecord
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body model.SysOperationRecord true "Delete SysOperationRecord"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Deletion successful"}"
// @Router /sysOperationRecord/deleteSysOperationRecord [delete]
export const deleteSysOperationRecord = (data) => {
  return service({
    url: '/sysOperationRecord/deleteSysOperationRecord',
    method: 'delete',
    data
  })
}

// @Tags SysOperationRecord
// @Summary Batch delete SysOperationRecord
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.IdsReq true "Batch delete SysOperationRecord"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Deletion successful"}"
// @Router /sysOperationRecord/deleteSysOperationRecordByIds [delete]
export const deleteSysOperationRecordByIds = (data) => {
  return service({
    url: '/sysOperationRecord/deleteSysOperationRecordByIds',
    method: 'delete',
    data
  })
}

// @Tags SysOperationRecord
// @Summary Get SysOperationRecord list by page
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.PageInfo true "Get SysOperationRecord list by page"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"Retrieval successful"}"
// @Router /sysOperationRecord/getSysOperationRecordList [get]
export const getSysOperationRecordList = (params) => {
  return service({
    url: '/sysOperationRecord/getSysOperationRecordList',
    method: 'get',
    params
  })
}
