package monitor

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"time"

	"xray-iplimit-blocker/config"
)

type Violation struct {
	Email     string
	IP        string
	Timestamp time.Time
}

type LogMonitor struct {
	cfg    *config.Config
	file   *os.File
	reader *bufio.Reader
	regex  *regexp.Regexp
}

func NewLogMonitor(cfg *config.Config) (*LogMonitor, error) {
	regex := regexp.MustCompile(`\[LIMIT_IP\]\s*Email\s*=\s*(\S+)\s*\|\|\s*SRC\s*=\s*(\S+)`)
	return &LogMonitor{
		cfg:   cfg,
		regex: regex,
	}, nil
}

func (m *LogMonitor) Start(violations chan<- Violation) error {
	for {
		if _, err := os.Stat(m.cfg.LogFile); err == nil {
			break
		}
		fmt.Printf("[Monitor] Waiting for log file: %s\n", m.cfg.LogFile)
		time.Sleep(5 * time.Second)
	}

	file, err := os.Open(m.cfg.LogFile)
	if err != nil {
		return fmt.Errorf("failed to open log file: %w", err)
	}
	m.file = file

	file.Seek(0, 2)
	m.reader = bufio.NewReader(file)

	fmt.Printf("[Monitor] Started monitoring: %s\n", m.cfg.LogFile)

	go func() {
		for {
			line, err := m.reader.ReadString('\n')
			if err != nil {
				time.Sleep(500 * time.Millisecond)
				continue
			}

			if v := m.parseLine(line); v != nil {
				if m.isIPBypassed(v.IP) {
					continue
				}
				violations <- *v
			}
		}
	}()

	return nil
}

func (m *LogMonitor) parseLine(line string) *Violation {
	matches := m.regex.FindStringSubmatch(line)
	if len(matches) < 3 {
		return nil
	}

	return &Violation{
		Email:     matches[1],
		IP:        matches[2],
		Timestamp: time.Now(),
	}
}

func (m *LogMonitor) isIPBypassed(ip string) bool {
	for _, bypassIP := range m.cfg.BypassIPs {
		if ip == bypassIP {
			return true
		}
	}
	return false
}

func (m *LogMonitor) Close() error {
	if m.file != nil {
		return m.file.Close()
	}
	return nil
}
