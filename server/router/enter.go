package router

import (
	"github.com/flipped-aurora/gin-vue-admin/server/router/admin"
	"github.com/flipped-aurora/gin-vue-admin/server/router/example"
	"github.com/flipped-aurora/gin-vue-admin/server/router/public"
	"github.com/flipped-aurora/gin-vue-admin/server/router/system"
)

type RouterGroup struct {
	System  system.RouterGroup
	Example example.RouterGroup
	Admin   admin.RouterGroup
	Public  public.RouterGroup
}

var RouterGroupApp = new(RouterGroup)
