package firewall

import (
	"fmt"
	"os/exec"
	"sync"
	"time"
)

type Block struct {
	IP        string
	Email     string
	ExpiresAt time.Time
}

type UnblockEvent struct {
	IP    string
	Email string
}

type Firewall struct {
	mode      string
	blocks    map[string]*Block
	mu        sync.RWMutex
	unblockCh chan UnblockEvent
}

func NewFirewall(mode string) *Firewall {
	fw := &Firewall{
		mode:      mode,
		blocks:    make(map[string]*Block),
		unblockCh: make(chan UnblockEvent, 100),
	}
	go fw.cleanupLoop()
	return fw
}

func (f *Firewall) UnblockEvents() <-chan UnblockEvent {
	return f.unblockCh
}

func (f *Firewall) BlockIP(ip, email string, durationSeconds int) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if _, exists := f.blocks[ip]; exists {
		fmt.Printf("[Firewall] IP already blocked: %s\n", ip)
		return nil
	}

	var cmd *exec.Cmd
	if f.mode == "nft" {
		cmd = exec.Command("nft", "add", "rule", "inet", "filter", "input", "ip", "saddr", ip, "drop")
	} else {
		cmd = exec.Command("iptables", "-I", "INPUT", "-s", ip, "-j", "DROP")
	}

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to block IP %s: %w", ip, err)
	}

	exec.Command("conntrack", "-D", "-s", ip).Run()

	f.blocks[ip] = &Block{
		IP:        ip,
		Email:     email,
		ExpiresAt: time.Now().Add(time.Duration(durationSeconds) * time.Second),
	}

	fmt.Printf("[Firewall] Blocked IP: %s (email: %s, duration: %ds)\n", ip, email, durationSeconds)
	return nil
}

func (f *Firewall) UnblockIP(ip string) error {
	f.mu.Lock()

	block, exists := f.blocks[ip]
	if !exists {
		f.mu.Unlock()
		return nil
	}
	email := block.Email

	var cmd *exec.Cmd
	if f.mode == "nft" {
		cmd = exec.Command("nft", "delete", "rule", "inet", "filter", "input", "ip", "saddr", ip, "drop")
	} else {
		cmd = exec.Command("iptables", "-D", "INPUT", "-s", ip, "-j", "DROP")
	}

	if err := cmd.Run(); err != nil {
		f.mu.Unlock()
		return fmt.Errorf("failed to unblock IP %s: %w", ip, err)
	}

	delete(f.blocks, ip)
	f.mu.Unlock()

	fmt.Printf("[Firewall] Unblocked IP: %s\n", ip)

	select {
	case f.unblockCh <- UnblockEvent{IP: ip, Email: email}:
	default:
	}

	return nil
}

func (f *Firewall) cleanupLoop() {
	ticker := time.NewTicker(30 * time.Second)
	for range ticker.C {
		f.cleanupExpired()
	}
}

func (f *Firewall) cleanupExpired() {
	f.mu.RLock()
	toRemove := make([]string, 0)
	for ip, block := range f.blocks {
		if time.Now().After(block.ExpiresAt) {
			toRemove = append(toRemove, ip)
		}
	}
	f.mu.RUnlock()

	for _, ip := range toRemove {
		f.UnblockIP(ip)
	}
}

func (f *Firewall) GetActiveBlocks() []*Block {
	f.mu.RLock()
	defer f.mu.RUnlock()

	blocks := make([]*Block, 0, len(f.blocks))
	for _, b := range f.blocks {
		blocks = append(blocks, b)
	}
	return blocks
}
