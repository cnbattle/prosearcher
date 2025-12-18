package request

type DefSN struct {
	BatchSN string `json:"batchSN" form:"batchSN"`
	Scene   string `json:"scene" form:"scene"`
}
