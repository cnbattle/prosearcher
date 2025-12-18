// Automatically generated template GeneratingTemplate
package admin

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
)

// generatingTemplate structure GeneratingTemplate
type GeneratingTemplate struct {
	global.GVA_MODEL
	Uid      uint   `json:"uid" form:"uid" gorm:"column:uid;comment:User ID;size:19;"`                                     // User ID
	Title    string `json:"title" form:"title" gorm:"column:title;comment:Name;size:191;uniqueIndex"`                      //Title
	Template string `json:"template" form:"template" gorm:"column:template;comment:Template;size:2048;"`                   //Template
	Status   *bool  `json:"status" form:"status" gorm:"column:status;comment:Status 1 for display, 0 for hidden;size:10;"` //Status
}

// TableName Custom table name for generatingTemplate GeneratingTemplate generating_template
func (GeneratingTemplate) TableName() string {
	return "generating_template"
}
