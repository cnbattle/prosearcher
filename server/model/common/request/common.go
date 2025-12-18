package request

// PageInfo defines a common input parameter structure for paging.
type PageInfo struct {
	Page     int    `json:"page" form:"page"`         // Page number
	PageSize int    `json:"pageSize" form:"pageSize"` // Size per page
	Keyword  string `json:"keyword" form:"keyword"`   // Keyword for searching
}

// GetById is a structure for finding a record by ID.
type GetById struct {
	ID int `json:"id" form:"id"` // Primary key ID
}

// Uint converts the ID to an unsigned integer.
func (r *GetById) Uint() uint {
	return uint(r.ID)
}

// IdsReq is a structure (batch retrieval of IDs) - the English comment is not clear due to the original text being in Chinese.
type IdsReq struct {
	Ids []int `json:"ids" form:"ids"`
}

// GetAuthorityId is a structure for getting a role by ID.
type GetAuthorityId struct {
	AuthorityId uint `json:"authorityId" form:"authorityId"` // Authority/Role ID
}

// Empty is an empty structure that can be used for various purposes, such as as a placeholder or for request structures without parameters.
type Empty struct{}
