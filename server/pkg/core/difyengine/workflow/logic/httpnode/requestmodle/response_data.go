package requestmodle

type ResponseData struct {
	StatusCode int               `json:"status_code"`
	Headers    map[string]string `json:"headers"`
	Body       string            `json:"body"`
	Files      map[string]string `json:"files"`
}

func NewResponseData(statusCode int, headers map[string]string, body string, files map[string]string) *ResponseData {
	return &ResponseData{
		StatusCode: statusCode,
		Headers:    headers,
		Body:       body,
		Files:      files,
	}

}

func EmptyResponseData() *ResponseData {
	return &ResponseData{
		StatusCode: 0,
		Headers:    make(map[string]string),
		Body:       "",
		Files:      make(map[string]string),
	}
}
