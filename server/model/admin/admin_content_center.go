package admin

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"gorm.io/datatypes"
)

// ContentCenter struct for ContentCenter table
type ContentCenter struct {
	global.GVA_MODEL
	Uid               uint           `json:"uid" form:"uid" gorm:"column:uid;comment:User ID;size:19;"` // User ID
	BatchSN           string         `json:"batchSN" form:"batchSN" gorm:"column:batch_sn;comment:Batch Serial Number;"`
	CompanyName       string         `json:"companyName" form:"companyName" gorm:"column:company_name;comment:Company Name;size:191;"`
	CompanyWebsite    string         `json:"companyWebsite" form:"companyWebsite" gorm:"column:company_website;comment:Company Website;size:191;"` // Company Website
	Style             uint           `json:"style" form:"style" gorm:"column:style;comment:Style;"`
	InformationSource string         `json:"informationSource" form:"informationSource" gorm:"column:information_source;comment:Information Source;type:text"`
	AnalyzeText       string         `json:"analyzeText" form:"analyzeText" gorm:"column:analyze_text;comment:Analysis Text;type:text"`
	TemplateName      string         `json:"templateName" form:"templateName" gorm:"column:template_name;comment:Template Name;"`
	Instruction       string         `json:"instruction" form:"instruction" gorm:"column:instruction;comment:Instruction;size:2048;"`
	Industry          string         `json:"industry" form:"industry" gorm:"column:industry;comment:Industry;size:191;"`              // Industry
	Location          string         `json:"location" form:"location" gorm:"column:location;comment:Location;size:191;"`              // Location
	OwnerName         string         `json:"ownerName" form:"ownerName" gorm:"column:owner_name;comment:Owner Name;size:191;"`        // Owner Name
	OwnerInfo         string         `json:"ownerInfo" form:"ownerInfo" gorm:"column:owner_info;comment:Owner Information;size:191;"` // Owner Information
	Highlights        datatypes.JSON `json:"highlights" form:"highlights" gorm:"column:highlights;comment:Highlights;"`               // Highlights
	HighlightsText    datatypes.JSON `json:"highlightsText" form:"highlightsText" gorm:"column:highlights_text;comment:Highlights;"`  // Highlight text
	Status            int            `json:"status" form:"status" gorm:"column:status;comment:Status;"`
	GeneratedContent  string         `json:"generatedContent" form:"generatedContent" gorm:"column:generated_content;comment:Generated Content;size:4096;"` // Generated Content
}

// TableName Custom table name for ContentCenter
func (ContentCenter) TableName() string {
	return "content_center"
}
