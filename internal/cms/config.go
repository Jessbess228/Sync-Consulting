package cms

import (
	"bufio"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	LayoutPath string
	Password   string
	BookingTo  string
	SMTP       SMTPConfig
}

type SMTPConfig struct {
	User string
	Pass string
	Host string
	Port string
}

// on startup, get values from env
func Load(appRoot string) Config {
	loadDotEnv(filepath.Join(appRoot, ".env"))

	config := Config{
		LayoutPath: filepath.Clean(getenv("LAYOUT_PATH", filepath.Join(appRoot, "public", "layout.json"))),
		Password:   strings.TrimSpace(os.Getenv("CMS_PASSWORD")),
		BookingTo:  getenv("BOOKING_TO", "jessicaberrydev@gmail.com"),
		SMTP: SMTPConfig{
			User: strings.TrimSpace(os.Getenv("SMTP_USER")),
			Pass: strings.TrimSpace(os.Getenv("SMTP_PASS")),
			Host: strings.TrimSpace(os.Getenv("SMTP_HOST")),
			Port: strings.TrimSpace(os.Getenv("SMTP_PORT")),
		},
	}

	config.LayoutPath = seedLayout(config.LayoutPath, filepath.Join(appRoot, "public", "layout.json"))

	if config.Password == "" {
		log.Print("CMS_PASSWORD is not set. Admin login and save are locked.")
	}
	if config.SMTP.User == "" || config.SMTP.Pass == "" {
		log.Print("SMTP_USER / SMTP_PASS are not set. Booking emails will fail until they are.")
	}
	return config
}

func getenv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// Read local .env file for secrets without exporting them
// in the shell. If Cloud Run already set a variable, we skip
func loadDotEnv(path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if err := scanner.Err(); err != nil {
			log.Printf("scanner err @ loadDotEnv", err)
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
			value = value[1 : len(value)-1]
		}
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}
}
