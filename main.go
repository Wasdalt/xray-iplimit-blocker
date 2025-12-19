package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"xray-iplimit-blocker/config"
	"xray-iplimit-blocker/firewall"
	"xray-iplimit-blocker/monitor"
	"xray-iplimit-blocker/webhook"
)

func main() {
	configPath := flag.String("config", "", "Path to config file")
	flag.Parse()

	fmt.Println("🔒 xray-iplimit-blocker starting...")

	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("📋 Configuration:\n")
	fmt.Printf("   LogFile: %s\n", cfg.LogFile)
	fmt.Printf("   BlockDuration: %dm\n", cfg.BlockDuration)
	fmt.Printf("   BlockMode: %s\n", cfg.BlockMode)
	fmt.Printf("   WebhookEnabled: %v\n", cfg.WebhookEnabled)
	if cfg.WebhookEnabled {
		fmt.Printf("   WaitForWebhook: %v\n", cfg.WaitForWebhook)
		fmt.Printf("   WebhookURL: %s\n", cfg.WebhookURL)
		fmt.Printf("   WebhookTimeout: %ds\n", cfg.WebhookTimeout)
	}

	webhookClient := webhook.NewClient(cfg)
	fw := firewall.NewFirewall(cfg.BlockMode)
	logMonitor, err := monitor.NewLogMonitor(cfg)
	if err != nil {
		fmt.Printf("Failed to create log monitor: %v\n", err)
		os.Exit(1)
	}

	violations := make(chan monitor.Violation, 100)

	if err := logMonitor.Start(violations); err != nil {
		fmt.Printf("Failed to start log monitor: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("✅ Started successfully, waiting for violations...")

	go func() {
		for v := range violations {
			handleViolation(cfg, webhookClient, fw, v)
		}
	}()

	go func() {
		for event := range fw.UnblockEvents() {
			if cfg.WebhookEnabled {
				webhookClient.SendUnblock(event.Email, event.IP)
			}
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	fmt.Println("\n🛑 Shutting down...")
	logMonitor.Close()
}

func handleViolation(cfg *config.Config, wh *webhook.Client, fw *firewall.Firewall, v monitor.Violation) {
	fmt.Printf("⚠️  Violation detected: email=%s, ip=%s\n", v.Email, v.IP)

	var action string
	var duration int

	if cfg.WebhookEnabled && cfg.WaitForWebhook {
		var err error
		action, duration, err = wh.SendAndWait(v.Email, v.IP)
		if err != nil {
			fmt.Printf("   Webhook error: %v, using default action\n", err)
			action = cfg.DefaultAction
			duration = cfg.BlockDuration * 60
		}
	} else {
		action = cfg.DefaultAction
		duration = cfg.BlockDuration * 60
	}

	switch action {
	case "ban":
		if err := fw.BlockIP(v.IP, v.Email, duration); err != nil {
			fmt.Printf("   Failed to block: %v\n", err)
		}
	case "ignore":
		fmt.Printf("   [IGNORE] IP: %s (email: %s)\n", v.IP, v.Email)
	case "warn":
		fmt.Printf("   [WARN] IP: %s (email: %s)\n", v.IP, v.Email)
	default:
		fmt.Printf("   Unknown action: %s\n", action)
		if cfg.DefaultAction == "ban" {
			fw.BlockIP(v.IP, v.Email, duration)
		}
	}
}
