package admin

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
)

// ContentBatch structure for ContentBatch
type ContentBatch struct {
	global.GVA_MODEL
	BatchSn   string `json:"batchSn" form:"batchSn" gorm:"column:batch_sn;comment:Batch Number;size:191;"` // Batch Number
	Filename  string `json:"filename" form:"filename" gorm:"column:filename;comment:File Name;size:191;"`  // File Name
	JobNum    int    `json:"jobNum" form:"jobNum" gorm:"column:job_num;comment:Job Count;size:10;"`        // Job Count
	Status    int    `json:"status" form:"status" gorm:"column:status;comment:Status;size:10;"`            // Status
	CreatedBy uint   `gorm:"column:created_by;comment:Created by"`
	UpdatedBy uint   `gorm:"column:updated_by;comment:Updated by"`
	DeletedBy uint   `gorm:"column:deleted_by;comment:Deleted by"`
}

// TableName returns the custom table name for ContentBatch
func (ContentBatch) TableName() string {
	return "content_batch"
}
