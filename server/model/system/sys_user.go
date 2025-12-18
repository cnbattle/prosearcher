package system

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/gofrs/uuid/v5"
)

type SysUser struct {
	global.GVA_MODEL
	UUID           uuid.UUID      `json:"uuid" gorm:"index;comment:User UUID"`
	Username       string         `json:"userName" gorm:"index;comment:User login name"`
	Password       string         `json:"-"  gorm:"comment:User login password"`
	NickName       string         `json:"nickName" gorm:"default:username;comment:User nickname"`
	SideMode       string         `json:"sideMode" gorm:"default:light;comment:User side theme"`
	HeaderImg      string         `json:"headerImg" gorm:"default:'':User avatar"`
	BaseColor      string         `json:"baseColor" gorm:"default:#fff;comment:Base color"`
	ActiveColor    string         `json:"activeColor" gorm:"default:#1890ff;comment:Active color"`
	AuthorityId    uint           `json:"authorityId" gorm:"default:888;comment:User role ID"`
	Authority      SysAuthority   `json:"authority" gorm:"foreignKey:AuthorityId;references:AuthorityId;comment:User role"`
	Authorities    []SysAuthority `json:"authorities" gorm:"many2many:sys_user_authority;"`
	Phone          string         `json:"phone"  gorm:"comment:User mobile number"`
	Email          string         `json:"email"  gorm:"comment:User email"`
	EmailSignature string         `json:"emailSignature" gorm:"type:text;comment:Email Signature"`
	Introduction   string         `json:"introduction" gorm:"type:text;comment:Personal introduction"`
	Education      string         `json:"education" gorm:"type:text;comment:Education"`
	WorkExperience string         `json:"workExperience" gorm:"type:text;comment:WorkExperience"`
	Family         string         `json:"family" gorm:"type:text;comment:Family"`
	Hobbies        string         `json:"hobbies" gorm:"type:text;comment:Hobbies"`
	Other          string         `json:"other" gorm:"type:text;comment:Other"`
	Enable         int            `json:"enable" gorm:"default:1;comment:User is frozen or not 1 normal 2 frozen"`
}

func (SysUser) TableName() string {
	return "sys_users"
}
