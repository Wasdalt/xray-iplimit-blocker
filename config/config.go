package config

import (
	"os"
	"regexp"
	"strconv"

	"gopkg.in/yaml.v3"
)

type Config struct {
	LogFile        string   `yaml:"LogFile"`
	BlockDuration  int      `yaml:"BlockDuration"`
	BlockMode      string   `yaml:"BlockMode"`
	WebhookEnabled bool     `yaml:"WebhookEnabled"`
	WaitForWebhook bool     `yaml:"WaitForWebhook"`
	WebhookURL     string   `yaml:"WebhookURL"`
	WebhookTimeout int      `yaml:"WebhookTimeout"`
	DefaultAction  string   `yaml:"DefaultAction"`
	UsernameRegex  string   `yaml:"UsernameRegex"`
	StorageDir     string   `yaml:"StorageDir"`
	BypassIPs      []string `yaml:"BypassIPs"`
	usernameRe     *regexp.Regexp
	Hostname       string
}

func DefaultConfig() *Config {
	return &Config{
		LogFile:        "/var/log/3xipl.log",
		BlockDuration:  30,
		BlockMode:      "iptables",
		WebhookEnabled: false,
		WaitForWebhook: true,
		WebhookURL:     "",
		WebhookTimeout: 5,
		DefaultAction:  "ban",
		UsernameRegex:  `^(.+)$`,
		StorageDir:     "/opt/iplimit-blocker",
		BypassIPs:      []string{"127.0.0.1", "::1"},
	}
}

func LoadConfig(configPath string) (*Config, error) {
	cfg := DefaultConfig()

	if configPath != "" {
		if data, err := os.ReadFile(configPath); err == nil {
			yaml.Unmarshal(data, cfg)
		}
	}

	// ENV overrides
	if v := os.Getenv("XUI_IP_WEBHOOK_ENABLE"); v == "true" {
		cfg.WebhookEnabled = true
	}
	if v := os.Getenv("XUI_IP_WAIT_WEBHOOK"); v != "" {
		cfg.WaitForWebhook = (v == "true")
	}
	if v := os.Getenv("XUI_IP_WEBHOOK_URL"); v != "" {
		cfg.WebhookURL = v
	}
	if v := os.Getenv("XUI_IP_WEBHOOK_TIMEOUT"); v != "" {
		if timeout, err := strconv.Atoi(v); err == nil {
			cfg.WebhookTimeout = timeout
		}
	}
	if v := os.Getenv("XUI_FAIL2BAN_BANTIME"); v != "" {
		if duration, err := strconv.Atoi(v); err == nil {
			cfg.BlockDuration = duration
		}
	}
	if v := os.Getenv("XUI_IP_LOG_FILE"); v != "" {
		cfg.LogFile = v
	} else if v := os.Getenv("IPLIMIT_LOG_FILE"); v != "" {
		cfg.LogFile = v
	}
	if v := os.Getenv("IPLIMIT_BLOCK_MODE"); v != "" {
		cfg.BlockMode = v
	}
	if v := os.Getenv("XUI_IP_DEFAULT_ACTION"); v != "" {
		if v == "ban" || v == "ignore" || v == "warn" {
			cfg.DefaultAction = v
		}
	}
	if v := os.Getenv("IPLIMIT_STORAGE_DIR"); v != "" {
		cfg.StorageDir = v
	}
	if v := os.Getenv("XUI_IP_USERNAME_REGEX"); v != "" {
		cfg.UsernameRegex = v
	}

	var err error
	cfg.usernameRe, err = regexp.Compile(cfg.UsernameRegex)
	if err != nil {
		cfg.usernameRe = regexp.MustCompile(`^(.+)$`)
	}

	cfg.Hostname, _ = os.Hostname()

	return cfg, nil
}

func (c *Config) ProcessUsername(rawUsername string) string {
	if c.usernameRe == nil {
		return rawUsername
	}
	matches := c.usernameRe.FindStringSubmatch(rawUsername)
	if len(matches) > 1 {
		return matches[1]
	}
	return rawUsername
}
