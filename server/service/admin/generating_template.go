package admin

import (
	"errors"
	"regexp"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/admin"
	adminReq "github.com/flipped-aurora/gin-vue-admin/server/model/admin/request"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/request"
)

type GeneratingTemplateService struct {
}

// CreateTemplateGenerationService creates a record in the template generation table.
func (generatingTemplateService *GeneratingTemplateService) CreateGeneratingTemplate(generatingTemplate *admin.GeneratingTemplate) (err error) {

	// generatingTemplate.Template
	err = generatingTemplateService.checkTemplateText(generatingTemplate.Template)
	if err != nil {
		return err
	}
	err = global.GVA_DB.Create(generatingTemplate).Error
	return err
}

// DeleteTemplateGenerationService deletes a record from the template generation table.
func (generatingTemplateService *GeneratingTemplateService) DeleteGeneratingTemplate(generatingTemplate admin.GeneratingTemplate) (err error) {
	err = global.GVA_DB.Delete(&generatingTemplate).Error
	return err
}

// DeleteTemplateGenerationsByIdsService deletes multiple records from the template generation table by IDs.
func (generatingTemplateService *GeneratingTemplateService) DeleteGeneratingTemplateByIds(ids request.IdsReq) (err error) {
	err = global.GVA_DB.Delete(&[]admin.GeneratingTemplate{}, "id in ?", ids.Ids).Error
	return err
}

// UpdateTemplateGenerationService updates a record in the template generation table.
func (generatingTemplateService *GeneratingTemplateService) UpdateGeneratingTemplate(generatingTemplate admin.GeneratingTemplate) (err error) {

	// generatingTemplate.Template
	err = generatingTemplateService.checkTemplateText(generatingTemplate.Template)
	if err != nil {
		return err
	}

	err = global.GVA_DB.Save(&generatingTemplate).Error
	return err
}

func (generatingTemplateService *GeneratingTemplateService) checkTemplateText(str string) (err error) {
	re := regexp.MustCompile(`\{\{([^}]+)\}\}`)
	// find all placeholder in text
	matches := re.FindAllStringSubmatch(str, -1)
	if len(matches) > 2 {
		return errors.New("allow 2 variables in the templ")
	}
	support := []string{"{{NAME}}", "{{LLM}}"}
	for _, match := range matches {
		var ok bool
		for _, v := range support {
			if match[0] == v {
				ok = true
				break
			}
		}
		if !ok {
			return errors.New("there are unsupported variables present: " + match[0])
		}
	}

	return nil
}

// GetTemplateGenerationService retrieves a record from the template generation table by ID.
func (generatingTemplateService *GeneratingTemplateService) GetGeneratingTemplate(id uint) (generatingTemplate admin.GeneratingTemplate, err error) {
	err = global.GVA_DB.Where("id = ?", id).First(&generatingTemplate).Error
	return
}

// GetTemplateGenerationsInfoListService retrieves paginated records from the template generation table.
func (generatingTemplateService *GeneratingTemplateService) GetGeneratingTemplateInfoList(uid uint, info adminReq.GeneratingTemplateSearch) (list []admin.GeneratingTemplate, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	// Create a database instance
	db := global.GVA_DB.Model(&admin.GeneratingTemplate{})
	var generatingTemplates []admin.GeneratingTemplate
	// If there are conditions for search, the search statement will be created automatically below
	if info.StartCreatedAt != nil && info.EndCreatedAt != nil {
		db = db.Where("created_at BETWEEN ? AND ?", info.StartCreatedAt, info.EndCreatedAt)
	}
	db = db.Where("uid=?", uid)

	if info.Title != "" {
		db = db.Where("title = ?", info.Title)
	}

	if info.Status == 1 {
		db = db.Where("status = ?", info.Status)
	}

	err = db.Count(&total).Error
	if err != nil {
		return
	}

	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}

	err = db.Find(&generatingTemplates).Error
	return generatingTemplates, total, err
}
