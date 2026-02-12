package httpclient

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type JSONResponse struct {
	StatusCode int               `json:"status_code"`
	Status     string            `json:"status"`
	Headers    map[string]string `json:"headers"`
	Data       any               `json:"data"`
	RawBody    string            `json:"raw_body,omitempty"`
}

// String returns formatted JSON representation
func (jr *JSONResponse) String() string {
	data, _ := json.MarshalIndent(jr.Data, "", "  ")
	return fmt.Sprintf("Status: %s\nData:\n%s", jr.Status, string(data))
}

// FormatJSON returns data as formatted JSON string
func (jr *JSONResponse) FormatJSON() string {
	data, err := json.MarshalIndent(jr.Data, "", "  ")
	if err != nil {
		return fmt.Sprintf("%v", jr.Data)
	}
	return string(data)
}

// MarshalJSON for proper JSON encoding of the entire response
func (jr *JSONResponse) MarshalJSON() ([]byte, error) {
	type Alias JSONResponse
	return json.Marshal(&struct {
		*Alias
	}{
		Alias: (*Alias)(jr),
	})
}

func (c *Client) GetJSON(
	ctx context.Context,
	url string,
	out any,
) error {
	req, _ := http.NewRequest("GET", url, nil)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *Client) GetJSONWithResponse(
	ctx context.Context,
	url string,
) (*JSONResponse, error) {
	req, _ := http.NewRequest("GET", url, nil)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var data any
	if err := json.Unmarshal(body, &data); err != nil {
		data = string(body)
	}

	headers := make(map[string]string)
	for key, values := range resp.Header {
		if len(values) > 0 {
			headers[key] = values[0]
		}
	}

	return &JSONResponse{
		StatusCode: resp.StatusCode,
		Status:     resp.Status,
		Headers:    headers,
		Data:       data,
		RawBody:    string(body),
	}, nil
}
