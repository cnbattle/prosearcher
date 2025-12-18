package request

import (
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/model/common/request"
)

type ContentCenterSearch struct {
	StartCreatedAt *time.Time `json:"startCreatedAt" form:"startCreatedAt"`
	EndCreatedAt   *time.Time `json:"endCreatedAt" form:"endCreatedAt"`
	BatchSN        string     `json:"batchSN" form:"batchSN"`
	IDS            []string   `json:"ids[]" form:"ids[]"`
	request.PageInfo
}
