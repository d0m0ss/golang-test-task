package numbers

type addNumberReq struct {
	Value *int `json:"value" binding:"required"`
}
