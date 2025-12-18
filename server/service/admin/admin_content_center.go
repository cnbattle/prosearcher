package admin

import (
	"encoding/csv"

	"cnbattle.com/ai"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/admin"
	adminReq "github.com/flipped-aurora/gin-vue-admin/server/model/admin/request"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/request"
	"github.com/gin-gonic/gin"
)

type ContentCenterService struct {
}

// CreateContentCenter creates a record in the contentCenter table
func (contentCenterService *ContentCenterService) CreateContentCenter(contentCenter *admin.ContentCenter) (err error) {
	err = global.GVA_DB.Create(contentCenter).Error
	return err
}

// DeleteContentCenter deletes a record from the contentCenter table
func (contentCenterService *ContentCenterService) DeleteContentCenter(contentCenter admin.ContentCenter) (err error) {
	err = global.GVA_DB.Delete(&contentCenter).Error
	return err
}

// DeleteContentCenterByIds batch deletes records from the contentCenter table
func (contentCenterService *ContentCenterService) DeleteContentCenterByIds(ids request.IdsReq) (err error) {
	err = global.GVA_DB.Delete(&[]admin.ContentCenter{}, "id in ?", ids.Ids).Error
	return err
}

// UpdateContentCenter updates a record in the contentCenter table
func (contentCenterService *ContentCenterService) UpdateContentCenter(contentCenter admin.ContentCenter) (err error) {
	err = global.GVA_DB.Save(&contentCenter).Error
	return err
}

// GetContentCenter retrieves a record from the contentCenter table by id
func (contentCenterService *ContentCenterService) GetContentCenter(id uint) (contentCenter admin.ContentCenter, err error) {
	err = global.GVA_DB.Where("id = ?", id).First(&contentCenter).Error
	return
}

// GetContentCenterInfoList paginates and retrieves records from the contentCenter table
func (contentCenterService *ContentCenterService) GetContentCenterInfoList(info adminReq.ContentCenterSearch) (list []admin.ContentCenter, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	db := global.GVA_DB.Model(&admin.ContentCenter{})
	var contentCenters []admin.ContentCenter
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
	err = db.Order("id desc").Find(&contentCenters).Error
	return contentCenters, total, err
}

func (contentCenterService *ContentCenterService) GetContentCenterInfoListUser(uid uint, info adminReq.ContentCenterSearch) (list []admin.ContentCenter, total, batchCount int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	db := global.GVA_DB.Model(&admin.ContentCenter{})
	var contentCenters []admin.ContentCenter
	if info.StartCreatedAt != nil && info.EndCreatedAt != nil {
		db = db.Where("created_at BETWEEN ? AND ?", info.StartCreatedAt, info.EndCreatedAt)
	}
	db = db.Where("uid =?", uid)
	if info.Keyword != "" {
		keyword := "%" + info.Keyword + "%"
		db = db.Where("(company_name LIKE ? or owner_info LIKE ? or batch_sn LIKE ?)", keyword, keyword, keyword)
	}
	if info.BatchSN != "" {
		db = db.Where("batch_sn =?", info.BatchSN)
		global.GVA_DB.Model(&admin.ContentCenter{}).Where("uid =? and batch_sn =? and status = ?", uid, info.BatchSN, 0).Count(&batchCount)
	}
	err = db.Count(&total).Error
	if err != nil {
		return
	}
	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}
	err = db.Order("id desc").Find(&contentCenters).Error
	return contentCenters, total, batchCount, err
}

func (contentCenterService *ContentCenterService) CreateContentCenterUser(contentCenter *admin.ContentCenter) (err error) {
	contentCenter.Status = 9
	err = global.GVA_DB.Create(contentCenter).Error
	return err
}

func (contentCenterService *ContentCenterService) UpdateContentCenterUser(uid uint, contentCenter admin.ContentCenter) (err error) {
	err = global.GVA_DB.Save(&contentCenter).Error
	return err
}

func (contentCenterService *ContentCenterService) ExportCSV(uid uint, info adminReq.ContentCenterSearch, ctx *gin.Context) (err error) {
	db := global.GVA_DB.Model(&admin.ContentCenter{})
	var contentCenters []admin.ContentCenter
	db = db.Where("uid =?", uid)
	if len(info.IDS) > 0 {
		db = db.Where("id IN ?", info.IDS)
	}
	if info.Keyword != "" {
		keyword := "%" + info.Keyword + "%"
		db = db.Where("(company_name LIKE ? or owner_info LIKE ? or batch_sn LIKE ?)", keyword, keyword, keyword)
	}
	err = db.Order("id desc").Find(&contentCenters).Error
	if err != nil {
		return err
	}

	ctx.Header("Content-Disposition", "attachment; filename=data.csv")
	ctx.Header("Content-Type", "text/csv; charset=utf-8")

	writer := csv.NewWriter(ctx.Writer)
	defer writer.Flush()

	writer.Write([]string{
		"BatchSN", "ID", "Company Name", "Company Website", "Industry", "Location", "Owner Info", "Generated Content",
	})

	for _, record := range contentCenters {
		if err = writer.Write([]string{
			record.BatchSN,
			ai.ToString(record.ID),
			record.CompanyName,
			record.CompanyWebsite,
			record.Industry,
			record.Location,
			record.OwnerInfo,
			record.GeneratedContent,
		}); err != nil {
			return err
		}
	}
	return
}

func (contentCenterService *ContentCenterService) ApplyToAll(contentCenter admin.ContentCenter) (err error) {
	err = global.GVA_DB.Model(&admin.ContentCenter{}).Where("batch_sn =?", contentCenter.BatchSN).
		Update("highlights", contentCenter.Highlights).Error
	return err
}
