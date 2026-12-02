package notification

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type HTTPSMSSender struct {
	endpoint string
	token    string
	senderID string
	client   *http.Client
}

func NewHTTPSMSSender(endpoint, token, senderID string, client *http.Client) (*HTTPSMSSender, error) {
	parsed, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" ||
		parsed.User != nil || parsed.Fragment != "" {
		return nil, errors.New("SMS endpoint must be an absolute HTTPS URL")
	}
	if strings.TrimSpace(token) == "" {
		return nil, errors.New("SMS API token is required")
	}
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &HTTPSMSSender{
		endpoint: parsed.String(),
		token:    token,
		senderID: strings.TrimSpace(senderID),
		client:   client,
	}, nil
}

func (s *HTTPSMSSender) Send(ctx context.Context, recipient, _ string, body string) error {
	if strings.TrimSpace(recipient) == "" || strings.TrimSpace(body) == "" {
		return errors.New("SMS recipient and message are required")
	}
	payload := struct {
		To       string `json:"to"`
		Message  string `json:"message"`
		SenderID string `json:"sender_id,omitempty"`
	}{recipient, body, s.senderID}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return errors.New("encode SMS request")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint, bytes.NewReader(encoded))
	if err != nil {
		return errors.New("create SMS request")
	}
	request.Header.Set("Authorization", "Bearer "+s.token)
	request.Header.Set("Content-Type", "application/json")
	response, err := s.client.Do(request)
	if err != nil {
		return errors.New("SMS provider request failed")
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("SMS provider returned HTTP status %d", response.StatusCode)
	}
	return nil
}
