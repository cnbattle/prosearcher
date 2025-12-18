package request

// PublicAPIListReq defines the structure for a request that retrieves a list of public APIs.
type PublicAPIListReq struct {
	Page int `json:"page" form:"page"` // Page number
	// PageSize int    `json:"pageSize" form:"pageSize"` // Page size per request (commented out)
	Keyword          string `json:"keyword" form:"keyword"`                   // Keyword for searching
	ServiceAudience  string `json:"serviceAudience" form:"serviceAudience"`   // Target audience for the service
	ServiceField     string `json:"serviceField" form:"serviceField"`         // Field in which the service operates
	ServiceArea      string `json:"serviceArea" form:"serviceArea"`           // Provincial level service area
	ServiceAreaRange string `json:"serviceAreaRange" form:"serviceAreaRange"` // Specific regional service area
	CateName         string `json:"cateName" form:"cateName"`                 // Category name for classification
	Source           string `json:"source" form:"source"`                     // Source of the service or data
}
