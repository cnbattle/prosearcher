package example

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
)

// ExaFileUploadAndDownload represents the model for file upload and download examples.
type ExaFileUploadAndDownload struct {
	global.GVA_MODEL
	Name string `json:"name" gorm:"comment:'file name'"` // The name of the file
	Url  string `json:"url" gorm:"comment:'file URL'"`   // The URL where the file is located
	Tag  string `json:"tag" gorm:"comment:'file tag'"`   // The tag for the file
	Key  string `json:"key" gorm:"comment:'identifier'"` // The unique identifier for the file
}

// TableName sets the table name for the ExaFileUploadAndDownload model.
func (ExaFileUploadAndDownload) TableName() string {
	return "exa_file_upload_and_downloads"
}
