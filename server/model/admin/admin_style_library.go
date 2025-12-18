package admin

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
)

// StyleLibrary struct for styleLibrary table
type StyleLibrary struct {
	global.GVA_MODEL
	Uid     *int   `json:"uid" form:"uid" gorm:"column:uid;comment:User ID, System Default 0;size:19;"` // User ID, System Default 0
	Title   string `json:"title" form:"title" gorm:"column:title;comment:Name;size:191;"`               // Name
	Desc    string `json:"desc" form:"desc" gorm:"column:desc;comment:Description;size:191;"`           // Description
	Cover   string `json:"cover" form:"cover" gorm:"column:cover;comment:Cover Image;size:191;"`        // Cover Image
	Prompts string `json:"prompts" form:"prompts" gorm:"column:prompts;comment:Prompts;size:2048;"`     // Prompts
}

// TableName custom table name for StyleLibrary
func (StyleLibrary) TableName() string {
	return "style_library"
}
