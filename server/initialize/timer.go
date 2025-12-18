package initialize

import (
	"fmt"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/task"
	"github.com/robfig/cron/v3"
)

func Timer() {
	go func() {
		var option []cron.Option
		option = append(option, cron.WithSeconds())
		// Database cleanup scheduled task
		_, err := global.GVA_Timer.AddTaskByFunc("ClearDB", "@daily", func() {
			err := task.ClearTable(global.GVA_DB) // The scheduled task method is defined in the task package
			if err != nil {
				fmt.Println("timer error:", err)
			}
		}, "Scheduled database cleanup for logs and blacklist", option...)
		if err != nil {
			fmt.Println("add timer error:", err)
		}
	}()
}
