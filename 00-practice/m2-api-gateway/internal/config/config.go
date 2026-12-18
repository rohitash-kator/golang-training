package config

import (
	"bufio"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
)

type Settings struct {
	ListenAddress      string
	JWTSecret          []byte
	CustomerServiceURL *url.URL
	PlanCatalogueURL   *url.URL
	RedisURL           string
}

func Load() (Settings, error) {
	values, err := loadDotEnv(".env")
	if err != nil {
		return Settings{}, err
	}

	listenAddress := value("LISTEN_ADD", values)
	if listenAddress == "" {
		listenAddress = ":8081"
	}

	secret := value("JWT_SECRET", values)
	if len(secret) < 32 {
		return Settings{}, fmt.Errorf("JWT_SECRET must contain at least 32 bytes")
	}

	customerURL, err := parseBaseURL("CUSTOMER_SERVICE_URL", value("CUSTOMER_SERVICE_URL", values))
	if err != nil {
		return Settings{}, err
	}

	catalogueURL, err := parseBaseURL("CATALOGUE_SERVICE_URL", value("CATALOGUE_SERVICE_URL", values))
	if err != nil {
		return Settings{}, err
	}

	redisURL := strings.TrimSpace(value("REDIS_URL", values))
	if redisURL == "" {
		return Settings{}, errors.New("REDIS_URL is required")
	}

	return Settings{
		ListenAddress:      listenAddress,
		JWTSecret:          []byte(secret),
		CustomerServiceURL: customerURL,
		PlanCatalogueURL:   catalogueURL,
		RedisURL:           redisURL,
	}, nil
}

func parseBaseURL(name string, raw string) (*url.URL, error) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") ||
		parsed.Hostname() == "" ||
		parsed.User != nil ||
		parsed.RawQuery != "" ||
		parsed.Fragment != "" ||
		parsed.Opaque != "" ||
		(parsed.Path != "" && parsed.Path != "/") {
		return nil, fmt.Errorf("%s must be an HTTP(S) base URL without a path", name)
	}

	return parsed, nil
}

func loadDotEnv(path string) (values map[string]string, resultErr error) {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}

	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}

	defer func() {
		if err := file.Close(); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("close %s: %w", path, err))
		}
	}()

	values = make(map[string]string)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), 64*1024)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber += 1
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, valueText, found := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		valueText = strings.TrimSpace(valueText)
		if !found || !validKey(key) {
			return nil, fmt.Errorf("%s:%d has an invalid environment entry", path, lineNumber)
		}
		if _, exists := values[key]; exists {
			return nil, fmt.Errorf("%s:%d repeats environment key %s", path, lineNumber, key)
		}
		values[key] = valueText
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	return values, nil
}

func value(key string, values map[string]string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}

	return values[key]
}

func validKey(key string) bool {
	if key == "" {
		return false
	}

	for idx, char := range key {
		if (char >= 'A' && char <= 'Z') ||
			(char >= 'a' && char <= 'z') ||
			(idx > 0 && char >= '0' && char <= '9') ||
			(idx > 0 && char == '_') {
			continue
		}
		return false
	}

	return true
}
