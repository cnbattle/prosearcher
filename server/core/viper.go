package core

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/flipped-aurora/gin-vue-admin/server/core/internal"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/gin-gonic/gin"

	_ "github.com/flipped-aurora/gin-vue-admin/server/packfile"
	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

// Viper configures and initializes viper for handling configuration files.
// Priority: command line > environment variables > default values
func Viper(path ...string) *viper.Viper {
	var config string

	if len(path) == 0 {
		flag.StringVar(&config, "c", "", "choose config file.")
		flag.Parse()
		if config == "" { // Check if the command line argument is empty
			if configEnv := os.Getenv(internal.ConfigEnv); configEnv == "" { // Check if the environment variable stored by internal.ConfigEnv constant is empty
				switch gin.Mode() {
				case gin.DebugMode:
					config = internal.ConfigDefaultFile
					fmt.Printf("You are using the %s Gin mode environment name, the config path is %s\n", gin.EnvGinMode, internal.ConfigDefaultFile)
				case gin.ReleaseMode:
					config = internal.ConfigReleaseFile
					fmt.Printf("You are using the %s Gin mode environment name, the config path is %s\n", gin.EnvGinMode, internal.ConfigReleaseFile)
				case gin.TestMode:
					config = internal.ConfigTestFile
					fmt.Printf("You are using the %s Gin mode environment name, the config path is %s\n", gin.EnvGinMode, internal.ConfigTestFile)
				}
			} else { // The environment variable stored by internal.ConfigEnv constant is not empty, assign the value to config
				config = configEnv
				fmt.Printf("You are using the %s environment variable, the config path is %s\n", internal.ConfigEnv, config)
			}
		} else { // The command line argument is not empty, assign the value to config
			fmt.Printf("You are using the value passed by the -c parameter, the config path is %s\n", config)
		}
	} else { // Assign the first value of the function's variable arguments to config
		config = path[0]
		fmt.Printf("You are using the value passed to func Viper(), the config path is %s\n", config)
	}

	v := viper.New()
	v.SetConfigFile(config)
	v.SetConfigType("yaml")
	err := v.ReadInConfig()
	if err != nil {
		panic(fmt.Errorf("Fatal error config file: %s \n", err))
	}
	v.WatchConfig()

	v.OnConfigChange(func(e fsnotify.Event) {
		fmt.Println("config file changed:", e.Name)
		if err = v.Unmarshal(&global.GVA_CONFIG); err != nil {
			fmt.Println(err)
		}
	})
	if err = v.Unmarshal(&global.GVA_CONFIG); err != nil {
		panic(err)
	}

	// Root adaptability: find the corresponding migration location based on the root position to ensure the root path is valid
	global.GVA_CONFIG.AutoCode.Root, _ = filepath.Abs("..")
	return v
}
