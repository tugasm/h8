package utils

// Response : format respons yang sama dengan ms-sentosa-loanapp.
type Response[T any] struct {
	ResponseCode    string `json:"responseCode"`
	ResponseMessage string `json:"responseMessage"`
	Data            T      `json:"data"`
}

func (r *Response[T]) SetToSuccess() {
	r.ResponseCode, r.ResponseMessage = "2000000", "Success"
}
