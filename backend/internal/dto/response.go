package dto

type Response struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	Data      any    `json:"data,omitempty"`
	RequestID string `json:"request_id,omitempty"`
}

func Success(data any, requestID string) Response {
	return Response{Code: 0, Message: "ok", Data: data, RequestID: requestID}
}

func Failure(code int, message, requestID string) Response {
	return Response{Code: code, Message: message, RequestID: requestID}
}
