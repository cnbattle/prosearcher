package core

import (
	"fmt"
	"os"

	"github.com/flipped-aurora/gin-vue-admin/server/core/internal"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Zap retrieves a configured zap.Logger instance.
func Zap() (logger *zap.Logger) {
	if ok, _ := utils.PathExists(global.GVA_CONFIG.Zap.Director); !ok { // Check if the Director directory exists
		fmt.Printf("create %v directory\n", global.GVA_CONFIG.Zap.Director)
		_ = os.Mkdir(global.GVA_CONFIG.Zap.Director, os.ModePerm) // Create the Director directory if it does not exist
	}

	cores := internal.Zap.GetZapCores()        // Retrieve the zap cores based on configuration
	logger = zap.New(zapcore.NewTee(cores...)) // Create a new logger with the cores

	if global.GVA_CONFIG.Zap.ShowLine { // If the configuration specifies to show the line number
		logger = logger.WithOptions(zap.AddCaller()) // Add caller information to the logger
	}
	return logger
}
