package v1

import (
	"github.com/flipped-aurora/gin-vue-admin/server/api/v1/admin"
	"github.com/flipped-aurora/gin-vue-admin/server/api/v1/example"
	"github.com/flipped-aurora/gin-vue-admin/server/api/v1/public"
	"github.com/flipped-aurora/gin-vue-admin/server/api/v1/system"
)

type ApiGroup struct {
	SystemApiGroup  system.ApiGroup
	ExampleApiGroup example.ApiGroup
	AdminApiGroup   admin.ApiGroup
	PublicApiGtoup  public.ApiGroup
}

var ApiGroupApp = new(ApiGroup)
