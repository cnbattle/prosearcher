package request

import (
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
)

// Register User register structure
type Register struct {
	Username     string `json:"userName" example:"Username"`
	Password     string `json:"passWord" example:"Password"`
	NickName     string `json:"nickName" example:"Nickname"`
	HeaderImg    string `json:"headerImg" example:"Avatar Link"`
	AuthorityId  uint   `json:"authorityId" swaggertype:"string" example:"int Role ID"`
	Enable       int    `json:"enable" swaggertype:"string" example:"int Is Enabled"`
	AuthorityIds []uint `json:"authorityIds" swaggertype:"string" example:"[]uint Role IDs"`
	Phone        string `json:"phone" example:"Phone Number"`
	Email        string `json:"email" example:"Email Address"`
}

// User login structure
type Login struct {
	Username  string `json:"username"`  // Username
	Password  string `json:"password"`  // Password
	Captcha   string `json:"captcha"`   // Captcha
	CaptchaId string `json:"captchaId"` // Captcha ID
}

// Modify password structure
type ChangePasswordReq struct {
	ID          uint   `json:"-"`           // Extract user id from JWT to prevent privilege escalation
	Password    string `json:"password"`    // Password
	NewPassword string `json:"newPassword"` // New Password
}

// Modify user's auth structure
type SetUserAuth struct {
	AuthorityId uint `json:"authorityId"` // Role ID
}

// Modify user's authorities structure
type SetUserAuthorities struct {
	ID           uint
	AuthorityIds []uint `json:"authorityIds"` // Role IDs
}

type ChangeUserInfo struct {
	ID           uint                  `gorm:"primarykey"`                                                  // Primary Key ID
	NickName     string                `json:"nickName" gorm:"default:system user;comment:User Nickname"`   // User Nickname
	Phone        string                `json:"phone"  gorm:"comment:User Phone Number"`                     // User Phone Number
	AuthorityIds []uint                `json:"authorityIds" gorm:"-"`                                       // Role IDs
	Email        string                `json:"email"  gorm:"comment:User Email"`                            // User Email
	HeaderImg    string                `json:"headerImg" gorm:"default:'';comment:User Avatar"`             // User Avatar
	SideMode     string                `json:"sideMode"  gorm:"comment:User Side Theme"`                    // User Side Theme
	Enable       int                   `json:"enable" gorm:"comment:Freeze User"`                           // Freeze User
	Introduction string                `json:"introduction" gorm:"size:2048;comment:Personal Introduction"` // Personal Introduction
	Authorities  []system.SysAuthority `json:"-" gorm:"many2many:sys_user_authority;"`
}

type UpdateUserInfo struct {
	EmailSignature string `json:"emailSignature" gorm:"type:text;comment:Email Signature"`
	Education      string `json:"Education" gorm:"type:text;comment:Education"`
	WorkExperience string `json:"WorkExperience" gorm:"type:text;comment:WorkExperience"`
	Family         string `json:"Family" gorm:"type:text;comment:Family"`
	Hobbies        string `json:"Hobbies" gorm:"type:text;comment:Hobbies"`
	Other          string `json:"other" gorm:"type:text;comment:Other"`
}
