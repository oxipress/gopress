//go:build !devhub

package config

import "testing"

// A production build never takes the Manager's address from the environment;
// GoPress keeps it off unless PURSAE_HUB=on.
func TestProductionHubURLIsFixed(t *testing.T) {
	t.Setenv("PURSAE_HUB", "on")
	t.Setenv("PURSAE_HUB_URL", "https://evil.example.com")
	t.Setenv("PURSAE_DEV_HUB_URL", "http://localhost:8090")
	if got := Load().HubURL; got != DefaultHubURL {
		t.Errorf("HubURL = %q, want %q", got, DefaultHubURL)
	}
	t.Setenv("PURSAE_DEV_HUB_URL", "off")
	if got := Load().HubURL; got != DefaultHubURL {
		t.Errorf("HubURL with PURSAE_DEV_HUB_URL=off = %q", got)
	}
	if DevHub {
		t.Error("DevHub in a production build")
	}
}
