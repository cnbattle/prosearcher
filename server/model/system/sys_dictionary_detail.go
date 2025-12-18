// Automatically Generated Template for SysDictionaryDetail
package system

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
)

// If the struct contains time.Time, please import the time package
type SysDictionaryDetail struct {
	global.GVA_MODEL
	Label           string `json:"label" form:"label" gorm:"column:label;comment:Display Value"`     // Display Value
	Value           int    `json:"value" form:"value" gorm:"column:value;comment:Dictionary Value"`  // Dictionary Value
	Extend          string `json:"extend" form:"extend" gorm:"column:extend;comment:Extended Value"` // Extended Value
	Extend2         string `json:"extend2" form:"extend2" gorm:"-"`
	Status          *bool  `json:"status" form:"status" gorm:"column:status;comment:Enabled Status"`                               // Enabled Status
	Sort            int    `json:"sort" form:"sort" gorm:"type:varchar(512);column:sort;comment:Sorting Mark"`                     // Sorting Mark
	SysDictionaryID int    `json:"sysDictionaryID" form:"sysDictionaryID" gorm:"column:sys_dictionary_id;comment:Associated Mark"` // Associated Mark
}

func (SysDictionaryDetail) TableName() string {
	return "sys_dictionary_details"
}
