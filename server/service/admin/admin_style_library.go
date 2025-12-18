package admin

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/admin"
	adminReq "github.com/flipped-aurora/gin-vue-admin/server/model/admin/request"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/request"
)

type StyleLibraryService struct {
}

// CreateStyleLibrary creates a record in the styleLibrary table
func (styleLibraryService *StyleLibraryService) CreateStyleLibrary(styleLibrary *admin.StyleLibrary) (err error) {
	err = global.GVA_DB.Create(styleLibrary).Error
	return err
}

// DeleteStyleLibrary deletes a record from the styleLibrary table
func (styleLibraryService *StyleLibraryService) DeleteStyleLibrary(styleLibrary admin.StyleLibrary) (err error) {
	err = global.GVA_DB.Delete(&styleLibrary).Error
	return err
}

// DeleteStyleLibraryByIds batch deletes records from the styleLibrary table
func (styleLibraryService *StyleLibraryService) DeleteStyleLibraryByIds(ids request.IdsReq) (err error) {
	err = global.GVA_DB.Delete(&[]admin.StyleLibrary{}, "id in ?", ids.Ids).Error
	return err
}

// UpdateStyleLibrary updates a record in the styleLibrary table
func (styleLibraryService *StyleLibraryService) UpdateStyleLibrary(styleLibrary admin.StyleLibrary) (err error) {
	err = global.GVA_DB.Save(&styleLibrary).Error
	return err
}

// GetStyleLibrary retrieves a record from the styleLibrary table by id
func (styleLibraryService *StyleLibraryService) GetStyleLibrary(id uint) (styleLibrary admin.StyleLibrary, err error) {
	err = global.GVA_DB.Where("id = ?", id).First(&styleLibrary).Error
	return
}

// GetStyleLibraryInfoList paginates and retrieves records from the styleLibrary table
func (styleLibraryService *StyleLibraryService) GetStyleLibraryInfoList(info adminReq.StyleLibrarySearch) (list []admin.StyleLibrary, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	db := global.GVA_DB.Model(&admin.StyleLibrary{})
	var styleLibrarys []admin.StyleLibrary
	if info.StartCreatedAt != nil && info.EndCreatedAt != nil {
		db = db.Where("created_at BETWEEN ? AND ?", info.StartCreatedAt, info.EndCreatedAt)
	}
	db = db.Where("uid =?", 0)
	err = db.Count(&total).Error
	if err != nil {
		return
	}
	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}
	err = db.Find(&styleLibrarys).Error
	return styleLibrarys, total, err
}

// GetStyleLibraryInfoListForUser retrieves the style list for the user side
func (styleLibraryService *StyleLibraryService) GetStyleLibraryInfoListForUser(uid uint, info adminReq.StyleLibrarySearch) (list []admin.StyleLibrary, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	db := global.GVA_DB.Model(&admin.StyleLibrary{})
	var styleLibrarys []admin.StyleLibrary
	if info.StartCreatedAt != nil && info.EndCreatedAt != nil {
		db = db.Where("created_at BETWEEN ? AND ?", info.StartCreatedAt, info.EndCreatedAt)
	}
	switch info.Scene {
	case "systemd":
		db = db.Where("uid = ?", 0)
	case "user":
		db = db.Where("uid = ?", uid)
	default:
		db = db.Where("uid IN ?", []uint{0, uid})
	}
	err = db.Count(&total).Error
	if err != nil {
		return
	}
	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}
	err = db.Find(&styleLibrarys).Error
	return styleLibrarys, total, err
}
