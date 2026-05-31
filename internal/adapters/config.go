package adapters

import (
	"fmt"
	"os"
	"strings"
)

// EnvConfigProvider implements the ConfigProvider port using environment variables.
type EnvConfigProvider struct{}

func NewEnvConfigProvider() *EnvConfigProvider {
	return &EnvConfigProvider{}
}

func (e *EnvConfigProvider) GetString(key string) string {
	return os.Getenv(key)
}

func (e *EnvConfigProvider) Require(keys ...string) {
	var missing []string
	for _, key := range keys {
		if strings.TrimSpace(os.Getenv(key)) == "" {
			missing = append(missing, key)
		}
	}

	if len(missing) > 0 {
		panic(fmt.Sprintf("CRITICAL: missing mandatory environment variables for observability: %s", strings.Join(missing, ", ")))
	}
}
