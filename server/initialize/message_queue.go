package initialize

import (
	"fmt"
	"time"

	"cnbattle.com/ai"
	"github.com/flipped-aurora/gin-vue-admin/server/model/admin"
	"github.com/flipped-aurora/gin-vue-admin/server/service"
	"gorm.io/gorm"
)

var aiService = service.ServiceGroupApp.AdminServiceGroup.AiService

func GenMessageQueue(db *gorm.DB) {
	go func() {
		for {
			handleBatchGenMessage(db)
			time.Sleep(5 * time.Second)
		}
	}()
	go func() {
		for {
			handleBatchGenHeightlights(db)
			time.Sleep(5 * time.Second)
		}
	}()
}

func handleBatchGenMessage(db *gorm.DB) {
	list := make([]admin.ContentBatch, 0)
	db.Where("status =?", 2).Find(&list)
	for _, contentBatchem := range list {
		pool := ai.NewPool(10)
		list := make([]admin.ContentCenter, 0)
		db.Where("batch_sn =? and status IN ?", contentBatchem.BatchSn, []int{0, 1, 2}).Find(&list)
		for _, contentCenter := range list {
			pool.Add()
			tmp := contentCenter
			go func() {
				resp, err := aiService.GenMessageForContentCenter(db, &tmp)
				fmt.Println("handleBatch", resp, err)
				pool.Done()
			}()
		}
		pool.Wait()
		var count int64
		db.Model(&admin.ContentCenter{}).Where("batch_sn =? and status =?", contentBatchem.BatchSn, 2).Count(&count)
		if count == 0 {
			contentBatchem.Status = 3
			db.Save(&contentBatchem)
		}
	}
}

func handleBatchGenHeightlights(db *gorm.DB) {
	list := make([]admin.ContentBatch, 0)
	db.Where("status =?", 1).Find(&list)
	for _, value := range list {
		item := value
		list := make([]admin.ContentCenter, 0)
		db.Where("batch_sn =? and status IN ?", item.BatchSn, []int{0, 1}).Find(&list)
		pool := ai.NewPool(10)
		for _, item := range list {
			pool.Add()
			tmp := item
			go func() {
				resp, err := aiService.GenHighlightsForContentCenter(db, &tmp)
				fmt.Println("handleBatch", resp, err)
				pool.Done()
			}()
		}
		pool.Wait()
	}
}
