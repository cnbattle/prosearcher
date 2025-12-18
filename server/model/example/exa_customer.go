package example

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
)

// ExaCustomer defines the structure for a customer entity.
type ExaCustomer struct {
	global.GVA_MODEL                  // This likely includes common model fields such as an ID and timestamps.
	CustomerName       string         `json:"customerName" form:"customerName" gorm:"comment:'Customer Name'"`                   // Customer name
	CustomerPhoneData  string         `json:"customerPhoneData" form:"customerPhoneData" gorm:"comment:'Customer Phone Number'"` // Customer phone number
	SysUserID          uint           `json:"sysUserId" form:"sysUserId" gorm:"comment:'Management ID'"`                         // Management ID
	SysUserAuthorityID uint           `json:"sysUserAuthorityID" form:"sysUserAuthorityID" gorm:"comment:'Management Role ID'"`  // Management role ID
	SysUser            system.SysUser `json:"sysUser" form:"sysUser" gorm:"comment:'Management Details'"`                        // Details of the manager or administrator
}
