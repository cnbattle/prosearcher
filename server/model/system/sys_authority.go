package system

import (
	"time"
)

type SysAuthority struct {
	CreatedAt       time.Time       // Created At
	UpdatedAt       time.Time       // Updated At
	DeletedAt       *time.Time      `sql:"index"`
	AuthorityId     uint            `json:"authorityId" gorm:"not null;unique;primary_key;comment:Role ID;size:90"` // Role ID
	AuthorityName   string          `json:"authorityName" gorm:"comment:Role Name"`                                 // Role Name
	ParentId        *uint           `json:"parentId" gorm:"comment:Parent Role ID"`                                 // Parent Role ID
	DataAuthorityId []*SysAuthority `json:"dataAuthorityId" gorm:"many2many:sys_data_authority_id;"`
	Children        []SysAuthority  `json:"children" gorm:"-"`
	SysBaseMenus    []SysBaseMenu   `json:"menus" gorm:"many2many:sys_authority_menus;"`
	Users           []SysUser       `json:"-" gorm:"many2many:sys_user_authority;"`
	DefaultRouter   string          `json:"defaultRouter" gorm:"comment:Default Menu;default:dashboard"` // Default Menu (Default: dashboard)
}

func (SysAuthority) TableName() string {
	return "sys_authorities"
}
