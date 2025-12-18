package system

import (
	"strconv"
	"strings"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/request"
)

// SysAutoCodeHistory Record of Automated Migration of Code, Used for Rollback and Replay
type SysAutoCodeHistory struct {
	global.GVA_MODEL
	Package       string `json:"package"`
	BusinessDB    string `json:"businessDB"`
	TableName     string `json:"tableName"`
	RequestMeta   string `gorm:"type:text" json:"requestMeta,omitempty"`   // Structured Information Passed from the Frontend
	AutoCodePath  string `gorm:"type:text" json:"autoCodePath,omitempty"`  // Other Meta Information - Path;Path
	InjectionMeta string `gorm:"type:text" json:"injectionMeta,omitempty"` // Injected Content - RouterPath@FunctionName@RouterString;
	StructName    string `json:"structName"`
	StructCNName  string `json:"structCNName"`
	ApiIDs        string `json:"apiIDs,omitempty"` // Registered Content of the API Table
	Flag          int    `json:"flag"`             // Indicates the Corresponding Status - 0 for Creation, 1 for Rollback, etc.
}

// ToRequestIds Converts ApiIDs to request.IdsReq

func (m *SysAutoCodeHistory) ToRequestIds() request.IdsReq {
	if m.ApiIDs == "" {
		return request.IdsReq{}
	}
	slice := strings.Split(m.ApiIDs, ";")
	ids := make([]int, 0, len(slice))
	length := len(slice)
	for i := 0; i < length; i++ {
		id, _ := strconv.ParseInt(slice[i], 10, 32)
		ids = append(ids, int(id))
	}
	return request.IdsReq{Ids: ids}
}
