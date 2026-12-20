package internal

type WebhookResponse struct {
	Error []string `json:"error"`
	Data  any      `json:"data,omitempty"`
}

func FailedResponse(errorMsg string) *WebhookResponse {
	return &WebhookResponse{
		Error: []string{errorMsg},
	}
}

func SuccessResponse(data ...any) *WebhookResponse {
	return &WebhookResponse{
		Error: []string{},
		Data:  data,
	}
}

type RequestResponse struct {
	StatusCode int    `json:"status_code"`
	Error      string `json:"error"`
}
