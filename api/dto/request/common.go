package request

type Pagination struct {
	Page  int `json:"page" form:"page,default=1" binding:"min=1"`
	Limit int `json:"limit" form:"limit,default=10" binding:"min=1,max=100"`
}
