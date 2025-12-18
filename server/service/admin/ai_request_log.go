package admin

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/admin"
	adminReq "github.com/flipped-aurora/gin-vue-admin/server/model/admin/request"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/request"
)

type AiRequestLogService struct {
}

// CreateAiRequestLog creates an AiRequestLog record
func (aiRequestLogService *AiRequestLogService) CreateAiRequestLog(aiRequestLog *admin.AiRequestLog) (err error) {
	err = global.GVA_DB.Create(aiRequestLog).Error
	return err
}

// DeleteAiRequestLog deletes an AiRequestLog record
func (aiRequestLogService *AiRequestLogService) DeleteAiRequestLog(aiRequestLog admin.AiRequestLog) (err error) {
	err = global.GVA_DB.Delete(&aiRequestLog).Error
	return err
}

// DeleteAiRequestLogByIds batch deletes AiRequestLog records
func (aiRequestLogService *AiRequestLogService) DeleteAiRequestLogByIds(ids request.IdsReq) (err error) {
	err = global.GVA_DB.Delete(&[]admin.AiRequestLog{}, "id in ?", ids.Ids).Error
	return err
}

// UpdateAiRequestLog updates an AiRequestLog record
func (aiRequestLogService *AiRequestLogService) UpdateAiRequestLog(aiRequestLog admin.AiRequestLog) (err error) {
	err = global.GVA_DB.Save(&aiRequestLog).Error
	return err
}

// GetAiRequestLog gets an AiRequestLog record by id
func (aiRequestLogService *AiRequestLogService) GetAiRequestLog(id uint) (aiRequestLog admin.AiRequestLog, err error) {
	err = global.GVA_DB.Where("id = ?", id).First(&aiRequestLog).Error
	return
}

// GetAiRequestLogInfoList paginates and retrieves AiRequestLog records
func (aiRequestLogService *AiRequestLogService) GetAiRequestLogInfoList(uid uint, info adminReq.AiRequestLogSearch) (list []admin.AiRequestLog, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	// Initialize db
	db := global.GVA_DB.Model(&admin.AiRequestLog{})
	var aiRequestLogs []admin.AiRequestLog
	db = db.Where("uid =?", uid)
	// If there are conditions for the search, the query will be automatically generated below
	if info.StartCreatedAt != nil && info.EndCreatedAt != nil {
		db = db.Where("created_at BETWEEN ? AND ?", info.StartCreatedAt, info.EndCreatedAt)
	}
	err = db.Count(&total).Error
	if err != nil {
		return
	}

	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}

	err = db.Order("id desc").Find(&aiRequestLogs).Error
	return aiRequestLogs, total, err
}
