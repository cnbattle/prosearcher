package system

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
)

type SysBaseMenu struct {
	global.GVA_MODEL
	MenuLevel uint   `json:"-"`
	ParentId  string `json:"parentId" gorm:"comment:Parent Menu ID"`                    // Parent Menu ID
	Path      string `json:"path" gorm:"comment:Route Path"`                            // Route Path
	Name      string `json:"name" gorm:"comment:Route Name"`                            // Route Name
	Hidden    bool   `json:"hidden" gorm:"comment:Hidden in List"`                      // Hidden in List
	Component string `json:"component" gorm:"comment:Corresponding Frontend File Path"` // Corresponding Frontend File Path
	Sort      int    `json:"sort" gorm:"comment:Sorting Mark"`                          // Sorting Mark

	Meta `json:"meta" gorm:"embedded;comment:Additional Attributes"` // Additional Attributes

	SysAuthoritys []SysAuthority         `json:"authoritys" gorm:"many2many:sys_authority_menus;"`
	Children      []SysBaseMenu          `json:"children" gorm:"-"`
	Parameters    []SysBaseMenuParameter `json:"parameters"`
	MenuBtn       []SysBaseMenuBtn       `json:"menuBtn"`
}

type Meta struct {
	ActiveName  string `json:"activeName" gorm:"comment:Highlighted Menu"`
	KeepAlive   bool   `json:"keepAlive" gorm:"comment:Whether to Cache"`                                  // Whether to Cache
	DefaultMenu bool   `json:"defaultMenu" gorm:"comment:Whether it is a Basic Route (Under Development)"` // Whether it is a Basic Route (Under Development)
	Title       string `json:"title" gorm:"comment:Menu Name"`                                             // Menu Name
	Icon        string `json:"icon" gorm:"comment:Menu Icon"`                                              // Menu Icon
	CloseTab    bool   `json:"closeTab" gorm:"comment:Auto Close Tab"`                                     // Auto Close Tab
}

type SysBaseMenuParameter struct {
	global.GVA_MODEL
	SysBaseMenuID uint
	Type          string `json:"type" gorm:"comment:Whether the Parameter in the Address Bar is Params or Query"` // Whether the Parameter in the Address Bar is Params or Query
	Key           string `json:"key" gorm:"comment:Key of the Parameter in the Address Bar"`                      // Key of the Parameter in the Address Bar
	Value         string `json:"value" gorm:"comment:Value of the Parameter in the Address Bar"`                  // Value of the Parameter in the Address Bar
}

func (SysBaseMenu) TableName() string {
	return "sys_base_menus"
}
