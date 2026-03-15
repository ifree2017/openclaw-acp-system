package proxy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"openclaw-web/internal/config"
)

type GatewayProxy struct {
	client *http.Client
	config *config.Config
}

type ToolRequest struct {
	Tool       string      `json:"tool"`
	Action     string      `json:"action"`
	Args       interface{} `json:"args"`
	SessionKey string      `json:"sessionKey,omitempty"`
	DryRun     bool        `json:"dryRun,omitempty"`
}

type ToolResponse struct {
	Ok     bool                   `json:"ok"`
	Result *ToolResult            `json:"result,omitempty"`
	Error  map[string]interface{} `json:"error,omitempty"`
}

type ToolResult struct {
	Content []ContentItem   `json:"content"`
	Details json.RawMessage `json:"details"`
}

type ContentItem struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func NewGatewayProxy(cfg *config.Config) *GatewayProxy {
	return &GatewayProxy{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		config: cfg,
	}
}

func (p *GatewayProxy) InvokeTool(tool string, action string, args map[string]interface{}) (map[string]interface{}, error) {
	url := p.config.GatewayURL + "/tools/invoke"

	reqBody := ToolRequest{
		Tool:       tool,
		Action:     action,
		Args:       args,
		SessionKey: "main",
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.config.GatewayToken)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result ToolResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	if !result.Ok {
		errMsg := "unknown error"
		if result.Error != nil {
			if msg, ok := result.Error["message"].(string); ok {
				errMsg = msg
			}
		}
		return nil, fmt.Errorf("%s", errMsg)
	}

	if result.Result == nil {
		return map[string]interface{}{}, nil
	}

	if len(result.Result.Details) > 0 {
		var details map[string]interface{}
		if err := json.Unmarshal(result.Result.Details, &details); err == nil {
			return details, nil
		}
	}

	return map[string]interface{}{
		"raw": string(body),
	}, nil
}

func (p *GatewayProxy) GetWSEndpoint() string {
	return p.config.GatewayWS
}
