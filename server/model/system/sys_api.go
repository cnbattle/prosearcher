package system

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
)

type SysApi struct {
	global.GVA_MODEL
	Path        string `json:"path" gorm:"comment:API Path"`                       // API Path
	Description string `json:"description" gorm:"comment:API Chinese Description"` // API Chinese Description
	ApiGroup    string `json:"apiGroup" gorm:"comment:API Group"`                  // API Group
	Method      string `json:"method" gorm:"default:POST;comment:Method"`          // Method: Create POST (Default) | View GET | Update PUT | Delete DELETE
}

func (SysApi) TableName() string {
	return "sys_apis"
}
