package initialize

import (
	"net/http"

	swaggerFiles "github.com/swaggo/files"

	"github.com/flipped-aurora/gin-vue-admin/server/docs"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/flipped-aurora/gin-vue-admin/server/router"
	"github.com/gin-gonic/gin"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// Initialize the main router

func Routers() *gin.Engine {
	// Set to release mode
	if global.GVA_CONFIG.System.Env == "public" {
		gin.SetMode(gin.ReleaseMode)	// DebugMode, ReleaseMode, TestMode
	}

	Router := gin.New()
	Router.Use(gin.Recovery())
	if global.GVA_CONFIG.System.Env != "public" {
		Router.Use(gin.Logger())
	}

	InstallPlugin(Router)	// Install plugins
	systemRouter := router.RouterGroupApp.System
	exampleRouter := router.RouterGroupApp.Example

	// Provide a static address for user avatars and files
	Router.StaticFS(global.GVA_CONFIG.Local.StorePath, http.Dir(global.GVA_CONFIG.Local.StorePath))
	// Uncomment the following if you need to use HTTPS
	// Router.Use(middleware.LoadTls()) // Then change the startup mode in core/server.go to Router.RunTLS("port", "your .crt/.pem file", "your .key file")
	// CORS, if needed, you can uncomment the following
	// Router.Use(middleware.Cors()) // Allow all cross-origin requests
	// Router.Use(middleware.CorsByRules()) // Allow cross-origin requests according to the configured rules
	// global.GVA_LOG.Info("use middleware cors")
	docs.SwaggerInfo.BasePath = global.GVA_CONFIG.System.RouterPrefix
	Router.GET(global.GVA_CONFIG.System.RouterPrefix+"/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	global.GVA_LOG.Info("register swagger handler")
	// For easy addition of route group prefixes, used when deploying multiple servers

	PublicGroup := Router.Group(global.GVA_CONFIG.System.RouterPrefix)
	{
		// Health check
		PublicGroup.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, "ok")
		})
	}
	{
		systemRouter.InitBaseRouter(PublicGroup)	// Register basic feature routes without authentication
		systemRouter.InitInitRouter(PublicGroup)	// Automatically initialize related features
	}
	PrivateGroup := Router.Group(global.GVA_CONFIG.System.RouterPrefix)
	PrivateGroup.Use(middleware.JWTAuth()).Use(middleware.CasbinHandler())
	{
		// Register feature API routes
		systemRouter.InitApiRouter(PrivateGroup, PublicGroup)
		// JWT related routes
		systemRouter.InitJwtRouter(PrivateGroup)
		// Register user routes
		systemRouter.InitUserRouter(PrivateGroup)
		// Register menu routes
		systemRouter.InitMenuRouter(PrivateGroup)
		// System-related routes
		systemRouter.InitSystemRouter(PrivateGroup)
		// Permission-related routes
		systemRouter.InitCasbinRouter(PrivateGroup)
		// Create automated code
		systemRouter.InitAutoCodeRouter(PrivateGroup)
		// Register role routes
		systemRouter.InitAuthorityRouter(PrivateGroup)
		// Dictionary management
		systemRouter.InitSysDictionaryRouter(PrivateGroup)
		// Automated code history
		systemRouter.InitAutoCodeHistoryRouter(PrivateGroup)
		// Operation record
		systemRouter.InitSysOperationRecordRouter(PrivateGroup)
		// Dictionary details management
		systemRouter.InitSysDictionaryDetailRouter(PrivateGroup)
		// Authority button routes
		systemRouter.InitAuthorityBtnRouterRouter(PrivateGroup)
		// Export template
		systemRouter.InitSysExportTemplateRouter(PrivateGroup)
		// Customer routes
		exampleRouter.InitCustomerRouter(PrivateGroup)
		// File upload and download feature routes
		exampleRouter.InitFileUploadAndDownloadRouter(PrivateGroup)
	}
	{
		adminRouter := router.RouterGroupApp.Admin
		// Content center routes
		adminRouter.InitContentCenterRouter(PrivateGroup)
		// Style library routes
		adminRouter.InitStyleLibraryRouter(PrivateGroup)
		// AI routes
		adminRouter.InitAiRouter(PrivateGroup)
		// Content batch routes
		adminRouter.InitContentBatchRouter(PrivateGroup)
		adminRouter.InitGeneratingTemplateRouter(PrivateGroup)
		adminRouter.InitAiRequestLogRouter(PrivateGroup)
	}

	global.GVA_LOG.Info("router register success")
	return Router
}
