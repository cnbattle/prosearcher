package system

type SysAuthorityBtn struct {
	AuthorityId      uint           `gorm:"comment:Role ID"`
	SysMenuID        uint           `gorm:"comment:Menu ID"`
	SysBaseMenuBtnID uint           `gorm:"comment:Menu Button ID"`
	SysBaseMenuBtn   SysBaseMenuBtn ` gorm:"comment:Button Details"`
}
