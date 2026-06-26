package models

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

// DefaultBaseURL is where the public Sifting IO data plane lives. Most users
// never need to change it; the field exists mainly so the plugin can be pointed
// at a staging host during development.
const DefaultBaseURL = "https://api.sifting.io"

// PluginSettings holds the non-secret configuration for a single data source
// instance. It maps directly to the jsonData object saved by the config editor.
type PluginSettings struct {
	BaseURL string                `json:"baseUrl"`
	Secrets *SecretPluginSettings `json:"-"`
}

// SecretPluginSettings carries the values Grafana keeps encrypted and only ever
// hands to the backend (never back to the browser).
type SecretPluginSettings struct {
	APIKey string `json:"apiKey"`
}

// LoadPluginSettings parses the instance settings Grafana passes in, filling in
// the default base URL and decrypting the API key.
func LoadPluginSettings(source backend.DataSourceInstanceSettings) (*PluginSettings, error) {
	settings := PluginSettings{}
	if len(source.JSONData) > 0 {
		if err := json.Unmarshal(source.JSONData, &settings); err != nil {
			return nil, fmt.Errorf("could not unmarshal plugin settings: %w", err)
		}
	}

	settings.BaseURL = strings.TrimRight(strings.TrimSpace(settings.BaseURL), "/")
	if settings.BaseURL == "" {
		settings.BaseURL = DefaultBaseURL
	}

	settings.Secrets = loadSecretPluginSettings(source.DecryptedSecureJSONData)

	return &settings, nil
}

func loadSecretPluginSettings(source map[string]string) *SecretPluginSettings {
	return &SecretPluginSettings{
		APIKey: source["apiKey"],
	}
}
