package internal

import (
	"bytes"
	"net/http"
)

func SendRequest(endpoint string, payload []byte) RequestResponse {
	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(payload))
	if err != nil {
		return RequestResponse{StatusCode: 500, Error: err.Error()}
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return RequestResponse{StatusCode: 500, Error: err.Error()}
	}
	defer resp.Body.Close()

	return RequestResponse{StatusCode: resp.StatusCode, Error: ""}
}
