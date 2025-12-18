package admin

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math/rand"
	"mime/multipart"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/admin"
	adminReq "github.com/flipped-aurora/gin-vue-admin/server/model/admin/request"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/request"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ContentBatchService struct {
}

// CreateContentBatch creates a record for contentBatch
func (contentBatchService *ContentBatchService) CreateContentBatch(contentBatch *admin.ContentBatch) (err error) {
	err = global.GVA_DB.Create(contentBatch).Error
	return err
}

// DeleteContentBatch deletes a record for contentBatch
func (contentBatchService *ContentBatchService) DeleteContentBatch(contentBatch admin.ContentBatch) (err error) {
	err = global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&admin.ContentBatch{}).Where("id = ?", contentBatch.ID).Update("deleted_by", contentBatch.DeletedBy).Error; err != nil {
			return err
		}
		if err = tx.Delete(&contentBatch).Error; err != nil {
			return err
		}
		return nil
	})
	return err
}

// DeleteContentBatchByIds batch deletes records for contentBatch
func (contentBatchService *ContentBatchService) DeleteContentBatchByIds(ids request.IdsReq, deleted_by uint) (err error) {
	err = global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&admin.ContentBatch{}).Where("id in ?", ids.Ids).Update("deleted_by", deleted_by).Error; err != nil {
			return err
		}
		if err := tx.Where("id in ?", ids.Ids).Delete(&admin.ContentBatch{}).Error; err != nil {
			return err
		}
		return nil
	})
	return err
}

// UpdateContentBatch updates a record for contentBatch
func (contentBatchService *ContentBatchService) UpdateContentBatch(contentBatch admin.ContentBatch) (err error) {
	err = global.GVA_DB.Save(&contentBatch).Error
	return err
}

// GetContentBatch retrieves a record for contentBatch by id
func (contentBatchService *ContentBatchService) GetContentBatch(id uint) (contentBatch admin.ContentBatch, err error) {
	err = global.GVA_DB.Where("id = ?", id).First(&contentBatch).Error
	return
}

func (contentBatchService *ContentBatchService) GetContentBatchForSn(sn string) (contentBatch admin.ContentBatch, err error) {
	err = global.GVA_DB.Where("batch_sn = ?", sn).First(&contentBatch).Error
	return
}

// GetContentBatchInfoList paginates and retrieves records for contentBatch
func (contentBatchService *ContentBatchService) GetContentBatchInfoList(uid uint, info adminReq.ContentBatchSearch) (list []admin.ContentBatch, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	db := global.GVA_DB.Model(&admin.ContentBatch{})
	var contentBatchs []admin.ContentBatch
	if info.StartCreatedAt != nil && info.EndCreatedAt != nil {
		db = db.Where("created_at BETWEEN ? AND ?", info.StartCreatedAt, info.EndCreatedAt)
	}
	db = db.Where("created_by =?", uid)
	err = db.Count(&total).Error
	if err != nil {
		return
	}

	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}

	err = db.Order("id desc").Find(&contentBatchs).Error
	return contentBatchs, total, err
}

func (contentBatchService *ContentBatchService) CreateContentBatchUser(uid uint, file *multipart.FileHeader) (resp gin.H, err error) {
	err = global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		fileContent, err := file.Open()
		if err != nil {
			return err
		}
		defer fileContent.Close()
		reader := csv.NewReader(fileContent)
		records, err := reader.ReadAll()
		if err != nil {
			return err
		}

		ids := []string{"company_basic_information", "company_advanced_information", "user_basic_information", "user_extensive_information"}
		idsByte, _ := json.Marshal(ids)

		batchSN := contentBatchService.genNewBatchSN(tx)
		err = tx.Create(&admin.ContentBatch{
			CreatedBy: uid,
			BatchSn:   batchSN,
			Filename:  file.Filename,
			JobNum:    len(records) - 1,
			Status:    0,
		}).Error
		if err != nil {
			return err
		}

		styleId, err := contentBatchService.getStyleId(tx, uid)
		if err != nil {
			return err
		}

		cc := make([]admin.ContentCenter, 0)
		for i, record := range records {
			if i == 0 {
				continue
			}
			// "Company name", "Company website", "Industry", "Location", "OwnerName", "OwnerInfo", "Insutruction",
			cc = append(cc, admin.ContentCenter{
				Uid:            uid,
				BatchSN:        batchSN,
				Highlights:     idsByte,
				CompanyName:    record[0],
				CompanyWebsite: record[1],
				Industry:       record[2],
				Location:       record[3],
				OwnerName:      record[4],
				OwnerInfo:      record[5],
				Instruction:    record[6],
				TemplateName:   record[7],
				Style:          styleId,
				Status:         0,
			})
		}
		err = tx.Create(&cc).Error
		if err != nil {
			return err
		}
		resp = gin.H{
			"batchSN": batchSN,
		}
		return nil
	})
	return
}

func (contentBatchService *ContentBatchService) genNewBatchSN(db *gorm.DB) (batchSN string) {
	prefix := "batch_" + time.Now().Format("060102150405")
	rng := rand.New(rand.NewSource(time.Now().UnixNano())) // init a random generator

	for {
		randomSuffix := rng.Int63n(100000) // generate a random number between 0 and 99999
		batchSN = fmt.Sprintf("%s%05d", prefix, randomSuffix)

		// check if the generated batchSN already exists in the database
		var total int64
		db.Model(&admin.ContentBatch{}).Where("batch_sn = ?", batchSN).Count(&total)
		if total == 0 {
			// if the batchSN does not exist, return it
			return batchSN
		}
		// if the batchSN already exists, generate a new one and check again
	}
}

func (contentBatchService *ContentBatchService) getStyleId(db *gorm.DB, uid uint) (styleId uint, err error) {
	var styleLibrarys admin.StyleLibrary
	err = db.Model(&admin.StyleLibrary{}).Where("uid = ? and is_default =?", uid, 1).First(&styleLibrarys).Error
	if err != nil {
		// is empty
		err = db.Model(&admin.StyleLibrary{}).Where("uid = ? and is_default =?", 0, 1).First(&styleLibrarys).Error
		return styleLibrarys.ID, err
	}
	return styleLibrarys.ID, nil
}

func (contentBatchService *ContentBatchService) SubmitBatch(uid uint, req adminReq.DefSN) (resp gin.H, err error) {
	err = global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		if req.Scene == "analyze" {
			err = tx.Model(&admin.ContentBatch{}).Where("batch_sn =?", req.BatchSN).Update("status", 1).Error
			if err != nil {
				fmt.Println("err01", err)
				return err
			}
		} else {
			err = tx.Model(&admin.ContentBatch{}).Where("batch_sn =?", req.BatchSN).Update("status", 2).Error
			if err != nil {
				fmt.Println("err11", err)
				return err
			}
			err = tx.Model(&admin.ContentCenter{}).Where("batch_sn =?", req.BatchSN).Update("status", 1).Error
			if err != nil {
				fmt.Println("err22", err)
				return err
			}

		}
		return nil
	})
	return
}
