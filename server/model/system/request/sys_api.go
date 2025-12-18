package request

import (
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/request"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
)

// Struct for API Paging Condition Query and Sorting
type SearchApiParams struct {
	system.SysApi
	request.PageInfo
	OrderKey string `json:"orderKey"` // Sorting Key
	Desc     bool   `json:"desc"`     // Sorting Order: Ascending False (Default) | Descending True
}
