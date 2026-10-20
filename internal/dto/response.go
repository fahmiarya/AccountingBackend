package dto

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
}

type ErrorInfo struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

type PaginationMeta struct {
	CurrentPage int   `json:"current_page"`
	PageSize    int   `json:"page_size"`
	TotalItems  int64 `json:"total_items"`
	TotalPages  int   `json:"total_pages"`
}

type PaginatedResponse struct {
	Success    bool            `json:"success"`
	Data       interface{}     `json:"data"`
	Pagination *PaginationMeta `json:"pagination"`
}

func Success(data interface{}, message ...string) Response {
	msg := ""
	if len(message) > 0 {
		msg = message[0]
	}
	return Response{
		Success: true,
		Message: msg,
		Data:    data,
	}
}

func Fail(code, message string, details ...interface{}) Response {
	var det interface{}
	if len(details) > 0 {
		det = details[0]
	}
	return Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    code,
			Message: message,
			Details: det,
		},
	}
}
