package common

// Response 是各 Pitaya 组件对外使用的统一响应结构。
type Response struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

// NewResponse 构造统一响应。data 只取第一个值，保持接口调用简洁。
func NewResponse(code Code, msg string, data ...interface{}) *Response {
	var payload interface{}
	if len(data) > 0 {
		payload = data[0]
	}
	return &Response{Code: int(code), Msg: msg, Data: payload}
}
