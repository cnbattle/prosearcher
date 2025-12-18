package system

import (
	"github.com/flipped-aurora/gin-vue-admin/server/config"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"go.uber.org/zap"
)

// SystemConfigService struct is used to handle system configuration related operations.
type SystemConfigService struct{}

// @function: GetSystemConfig
// @description: Read the configuration file.
// @return: conf config.Server, err error

// GetSystemConfig retrieves the current server configuration.
func (systemConfigService *SystemConfigService) GetSystemConfig() (conf config.Server, err error) {
	return global.GVA_CONFIG, nil
}

// @function: SetSystemConfig
// @description: Set the configuration file.
// @param: system model.System
// @return: err error

// SetSystemConfig updates the server configuration with the provided system configuration.
func (systemConfigService *SystemConfigService) SetSystemConfig(system system.System) (err error) {
	cs := utils.StructToMap(system.Config)
	for k, v := range cs {
		global.GVA_VP.Set(k, v)
	}
	err = global.GVA_VP.WriteConfig()
	return err
}

// @function: GetServerInfo
// @description: Get server information.
// @return: server *utils.Server, err error

// GetServerInfo collects and returns information about the server's OS, CPU, RAM, and Disk.
func (systemConfigService *SystemConfigService) GetServerInfo() (server *utils.Server, err error) {
	var s utils.Server
	s.Os = utils.InitOS()
	if s.Cpu, err = utils.InitCPU(); err != nil {
		global.GVA_LOG.Error("Failed to initialize CPU info", zap.String("err", err.Error()))
		return &s, err
	}
	if s.Ram, err = utils.InitRAM(); err != nil {
		global.GVA_LOG.Error("Failed to initialize RAM info", zap.String("err", err.Error()))
		return &s, err
	}
	if s.Disk, err = utils.InitDisk(); err != nil {
		global.GVA_LOG.Error("Failed to initialize Disk info", zap.String("err", err.Error()))
		return &s, err
	}

	return &s, nil
}
