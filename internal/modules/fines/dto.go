package fines

type PayRequest struct {
	Amount float64 `json:"amount" validate:"required,gt=0"`
	Note   string  `json:"note"`
}

type WaiveRequest struct {
	Reason string `json:"reason"`
}