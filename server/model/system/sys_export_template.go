package system

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
)

// SysExportTemplate Struct for Export Template
type SysExportTemplate struct {
	global.GVA_MODEL
	Name         string `json:"name" form:"name" gorm:"column:name;comment:Template Name;"`                          // Template Name
	TableName    string `json:"tableName" form:"tableName" gorm:"column:table_name;comment:Table Name;"`             // Table Name
	TemplateID   string `json:"templateID" form:"templateID" gorm:"column:template_id;comment:Template Identifier;"` // Template Identifier
	TemplateInfo string `json:"templateInfo" form:"templateInfo" gorm:"column:template_info;type:text;"`             // Template Information
}
