package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)

const MAX_REQUEST_BODY_BYTES = 1 << 20

type API struct {
	ListenAddress string
	DatabaseURL   string
	JWTSecret     []byte
}

func LoadAPI() (API, error) {
	values, err := loadDotEnv(".env")
	if err != nil {
		return API{}, err
	}

	listenAddress := value("LISTEN_ADDR", values)
	if listenAddress == "" {
		listenAddress = ":8080"
	}

	databaseURL := strings.TrimSpace(value("DATABASE_URL", values))
	if databaseURL == "" {
		return API{}, errors.New("DATABASE_URL is required")
	}

	secret := value("JWT_SECRET", values)
	if len(secret) < 32 {
		return API{}, errors.New("JWT_SECRET must contain at least 32 bytes")
	}

	return API{
		ListenAddress: listenAddress,
		DatabaseURL:   databaseURL,
		JWTSecret:     []byte(secret),
	}, nil
}

func DatabaseURL() (string, error) {
	values, err := loadDotEnv(".env")
	if err != nil {
		return "", err
	}

	databaseURL := strings.TrimSpace(value("DATABASE_URL", values))
	if databaseURL == "" {
		return "", errors.New("DATABASE_URL is required")
	}

	return databaseURL, nil
}

func Value(name string) (string, error) {
	values, err := loadDotEnv(".env")
	if err != nil {
		return "", err
	}

	return value(name, values), nil
}

func loadDotEnv(path string) (values map[string]string, resultErr error) {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, err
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
		lineNumber++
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
		return nil, fmt.Errorf("read %s:%w", path, err)
	}

	return values, nil
}

func value(name string, values map[string]string) string {
	if value, exists := os.LookupEnv(name); exists {
		return value
	}

	return values[name]
}

func validKey(key string) bool {
	if key == "" {
		return false
	}

	for index, char := range key {
		if (char >= 'A' && char <= 'Z') || (char >= 'a' && char <= 'z') || (index > 0 && char >= '0' && char <= '9') || (index > 0 && char == '_') {
			continue
		}

		return false
	}
	return true
}
