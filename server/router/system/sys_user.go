package system

import (
	v1 "github.com/flipped-aurora/gin-vue-admin/server/api/v1"
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/gin-gonic/gin"
)

type UserRouter struct{}

func (s *UserRouter) InitUserRouter(Router *gin.RouterGroup) {
	userRouter := Router.Group("user").Use(middleware.OperationRecord())
	userRouterWithoutRecord := Router.Group("user")
	baseApi := v1.ApiGroupApp.SystemApiGroup.BaseApi
	{
		userRouter.POST("admin_register", baseApi.Register)               // Administrator register account
		userRouter.POST("changePassword", baseApi.ChangePassword)         // User change password
		userRouter.POST("setUserAuthority", baseApi.SetUserAuthority)     // Set user permissions
		userRouter.DELETE("deleteUser", baseApi.DeleteUser)               // Delete user
		userRouter.PUT("setUserInfo", baseApi.SetUserInfo)                // Set user information
		userRouter.PUT("setSelfInfo", baseApi.SetSelfInfo)                // Set self information
		userRouter.POST("setUserAuthorities", baseApi.SetUserAuthorities) // Set user permission group
		userRouter.POST("resetPassword", baseApi.ResetPassword)           // Set user permission group
		userRouter.POST("updateUserInfo", baseApi.UpdateUserInfo)         // Set user info
	}
	{
		userRouterWithoutRecord.POST("getUserList", baseApi.GetUserList) // Get paged user list
		userRouterWithoutRecord.GET("getUserInfo", baseApi.GetUserInfo)  // Get self information
	}
}
