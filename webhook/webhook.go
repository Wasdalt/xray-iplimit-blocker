package webhook

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"xray-iplimit-blocker/config"
)

type ViolationPayload struct {
	Event     string        `json:"event"`
	Client    ClientInfo    `json:"client"`
	Violation ViolationInfo `json:"violation"`
	Server    string        `json:"server"`
}

type ClientInfo struct {
	Email string `json:"email"`
}

type ViolationInfo struct {
	IP        string `json:"ip"`
	Reason    string `json:"reason"`
	Timestamp string `json:"timestamp"`
}

type WebhookResponse struct {
	Action   string `json:"action"`
	Duration int    `json:"duration"`
}

type Client struct {
	cfg  *config.Config
	http *http.Client
}

func NewClient(cfg *config.Config) *Client {
	return &Client{
		cfg: cfg,
		http: &http.Client{
			Timeout: time.Duration(cfg.WebhookTimeout) * time.Second,
		},
	}
}

func (c *Client) SendAndWait(email, ip string) (string, int, error) {
	if !c.cfg.WebhookEnabled || c.cfg.WebhookURL == "" {
		return "ban", c.cfg.BlockDuration * 60, nil
	}

	cleanEmail := c.cfg.ProcessUsername(email)

	payload := ViolationPayload{
		Event: "ip_limit_exceeded",
		Client: ClientInfo{
			Email: cleanEmail,
		},
		Violation: ViolationInfo{
			IP:        ip,
			Reason:    "ip_limit",
			Timestamp: time.Now().Format(time.RFC3339),
		},
		Server: c.cfg.Hostname,
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return "ban", c.cfg.BlockDuration * 60, fmt.Errorf("marshal error: %w", err)
	}

	resp, err := c.http.Post(c.cfg.WebhookURL, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		fmt.Printf("[Webhook] Request failed: %v\n", err)
		return "ban", c.cfg.BlockDuration * 60, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("[Webhook] Non-OK status: %d\n", resp.StatusCode)
		return "ban", c.cfg.BlockDuration * 60, nil
	}

	var webhookResp WebhookResponse
	if err := json.NewDecoder(resp.Body).Decode(&webhookResp); err != nil {
		fmt.Printf("[Webhook] Decode error: %v\n", err)
		return "ban", c.cfg.BlockDuration * 60, nil
	}

	duration := webhookResp.Duration
	if duration == 0 {
		duration = c.cfg.BlockDuration * 60
	}

	fmt.Printf("[Webhook] Response: action=%s, duration=%ds\n", webhookResp.Action, duration)
	return webhookResp.Action, duration, nil
}

type UnblockPayload struct {
	Event   string     `json:"event"`
	Client  ClientInfo `json:"client"`
	Unblock struct {
		IP        string `json:"ip"`
		Timestamp string `json:"timestamp"`
	} `json:"unblock"`
	Server string `json:"server"`
}

func (c *Client) SendUnblock(email, ip string) {
	if !c.cfg.WebhookEnabled || c.cfg.WebhookURL == "" {
		return
	}

	cleanEmail := c.cfg.ProcessUsername(email)

	payload := UnblockPayload{
		Event: "ip_unblocked",
		Client: ClientInfo{
			Email: cleanEmail,
		},
		Server: c.cfg.Hostname,
	}
	payload.Unblock.IP = ip
	payload.Unblock.Timestamp = time.Now().Format(time.RFC3339)

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		fmt.Printf("[Webhook] Unblock marshal error: %v\n", err)
		return
	}

	go func() {
		resp, err := c.http.Post(c.cfg.WebhookURL, "application/json", bytes.NewBuffer(jsonPayload))
		if err != nil {
			fmt.Printf("[Webhook] Unblock request failed: %v\n", err)
			return
		}
		resp.Body.Close()
		fmt.Printf("[Webhook] Unblock notification sent for IP: %s\n", ip)
	}()
}
