// Automatically generated template AiRequestLog
package admin

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
)

// aiRequestLog structure AiRequestLog
type AiRequestLog struct {
	global.GVA_MODEL
	Uid     uint   `json:"uid" form:"uid" gorm:"column:uid;comment:User ID, System Default 0;size:19;"` // User ID, System Default 0
	Scene   string `json:"scene" form:"scene" gorm:"column:scene;comment:Scene;size:128;"`              // Scene
	Model   string `json:"model" form:"model" gorm:"column:model;comment:model;size:128;"`              // model
	Prompts string `json:"prompts" form:"prompts" gorm:"type:text;column:prompts;comment:prompts"`      // prompts
	Body    string `json:"body" form:"body" gorm:"type:text;column:body;comment:request body"`          // request body
	Resp    string `json:"resp" form:"resp" gorm:"type:text;column:resp;comment:response body"`         // response body
}

// TableName Custom table name for aiRequestLog AiRequestLog ai_request_log
func (AiRequestLog) TableName() string {
	return "ai_request_log"
}
