// Automatically Generated Template for SysDictionary
package system

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
)

// If the struct contains time.Time, please import the time package
type SysDictionary struct {
	global.GVA_MODEL
	Name                 string                `json:"name" form:"name" gorm:"column:name;comment:Dictionary Name"` // Dictionary Name
	Type                 string                `json:"type" form:"type" gorm:"column:type;comment:Dictionary Type"` // Dictionary Type
	Status               *bool                 `json:"status" form:"status" gorm:"column:status;comment:Status"`    // Status
	Desc                 string                `json:"desc" form:"desc" gorm:"column:desc;comment:Description"`     // Description
	SysDictionaryDetails []SysDictionaryDetail `json:"sysDictionaryDetails" form:"sysDictionaryDetails"`
}

func (SysDictionary) TableName() string {
	return "sys_dictionaries"
}
