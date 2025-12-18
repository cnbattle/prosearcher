package system

import "github.com/flipped-aurora/gin-vue-admin/server/global"

type SysBaseMenuBtn struct {
	global.GVA_MODEL
	Name          string `json:"name" gorm:"comment:Button Key"`
	Desc          string `json:"desc" gorm:"comment:Button Remark"`
	SysBaseMenuID uint   `json:"sysBaseMenuID" gorm:"comment:Menu ID"`
}
