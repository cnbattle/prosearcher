package request

import (
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/model/common/request"
)

type PPLXParams struct {
	ID             uint   `json:"id" form:"id"`
	CompanyName    string `json:"companyName" form:"companyName"`
	CompanyWebsite string `json:"companyWebsite" form:"companyWebsite"`
	OwnerName      string `json:"ownerName" form:"ownerName"`
}

type GenMessageParams struct {
	AnalyzeText    string            `json:"analyzeText" form:"analyzeText" bindind:"required"`
	Highlights     []string          `json:"highlights" form:"highlights" bindind:"required"`
	HighlightsText map[string]string `json:"highlightsText" form:"highlightsText" bindind:"required"`
	Style          uint              `json:"style" form:"style" bindind:"required"`
	Instruction    string            `json:"instruction" form:"instruction" bindind:"required"`
	TemplateName   string            `json:"templateName" form:"templateName" bindind:"required"`
	CompanyName    string            `json:"companyName" form:"companyName"`
	CompanyWebsite string            `json:"companyWebsite" form:"companyWebsite"`
	OwnerName      string            `json:"ownerName" form:"ownerName"`
}

type OpenaiParams struct {
	StartCreatedAt *time.Time `json:"startCreatedAt" form:"startCreatedAt"`
	EndCreatedAt   *time.Time `json:"endCreatedAt" form:"endCreatedAt"`
	request.PageInfo
}
