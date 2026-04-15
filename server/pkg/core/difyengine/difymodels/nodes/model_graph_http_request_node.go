package nodes

type GraphHttpRequestBodyData struct {
	Type string                          `json:"type"`
	Data []GraphHttpRequestBodyDateInner `json:"data"`
}

type GraphHttpRequestBodyDateInner struct {
	Key   string   `json:"key"`
	Value string   `json:"value"`
	Id    string   `json:"id"`
	Type  string   `json:"type"`
	File  []string `json:"file"`
}

type GraphHttpRequestTimeoutDate struct {
	MaxConnectTimeout int `json:"max_connect_timeout"`
	MaxReadTimeout    int `json:"max_read_timeout"`
	MaxWriteTimeout   int `json:"max_write_timeout"`
	Connect           int `json:"connect"`
	Read              int `json:"read"`
	Write             int `json:"write"`
}

type GraphHttpRequestAuthorization struct {
	Type   string             `json:"type"`
	Config *AuthorizationData `json:"config"`
}

type AuthorizationData struct {
	Type   string `json:"type"`
	Header string `json:"header"`
	ApiKey string `json:"api_key"`
}

type GraphHttpRequestNodeData struct {
	Method        string                         `json:"method"`
	Url           string                         `json:"url"`
	Authorization *GraphHttpRequestAuthorization `json:"authorization"`
	Headers       string                         `json:"headers"`
	Params        string                         `json:"params"`
	Body          *GraphHttpRequestBodyData      `json:"body"`
	Timeout       *GraphHttpRequestTimeoutDate   `json:"timeout"`
}
