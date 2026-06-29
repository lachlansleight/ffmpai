// Package secrets stores and retrieves provider API keys in the OS keychain
// (macOS Keychain, Windows Credential Manager, libsecret on Linux), falling
// back to a per-provider environment variable when the keychain is unavailable.
package secrets

import (
	"errors"
	"fmt"
	"os"

	"github.com/zalando/go-keyring"
)

const service = "ffmpai"

// EnvVar returns the environment variable consulted as a fallback / override for
// a provider's API key.
func EnvVar(provider string) string {
	switch provider {
	case "anthropic":
		return "ANTHROPIC_API_KEY"
	case "openai":
		return "OPENAI_API_KEY"
	case "gemini":
		return "GEMINI_API_KEY"
	default:
		return ""
	}
}

// Set stores the API key for a provider in the OS keychain.
func Set(provider, key string) error {
	return keyring.Set(service, provider, key)
}

// Get returns the API key for a provider. An explicitly set environment variable
// always wins; otherwise the keychain is consulted.
func Get(provider string) (string, error) {
	if env := EnvVar(provider); env != "" {
		if v := os.Getenv(env); v != "" {
			return v, nil
		}
	}
	key, err := keyring.Get(service, provider)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", fmt.Errorf("no API key found for %s — run `ffmpai setup` or set %s", provider, EnvVar(provider))
	}
	if err != nil {
		return "", err
	}
	return key, nil
}
