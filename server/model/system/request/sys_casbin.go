package request

// Casbin Info Structure
type CasbinInfo struct {
	Path   string `json:"path"`   // Path
	Method string `json:"method"` // Method
}

// Casbin Structure for Input Parameters
type CasbinInReceive struct {
	AuthorityId uint         `json:"authorityId"` // Authority ID
	CasbinInfos []CasbinInfo `json:"casbinInfos"`
}

func DefaultCasbin() []CasbinInfo {
	return []CasbinInfo{
		{Path: "/menu/getMenu", Method: "POST"},
		{Path: "/jwt/jsonInBlacklist", Method: "POST"},
		{Path: "/base/login", Method: "POST"},
		{Path: "/user/admin_register", Method: "POST"},
		{Path: "/user/changePassword", Method: "POST"},
		{Path: "/user/setUserAuthority", Method: "POST"},
		{Path: "/user/setUserInfo", Method: "PUT"},
		{Path: "/user/getUserInfo", Method: "GET"},
	}
}
