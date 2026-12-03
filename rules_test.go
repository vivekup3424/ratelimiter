package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestParseExampleRulesFile(t *testing.T) {
	rules, err := LoadRules("rules.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 3 {
		t.Fatalf("want 3 rules, got %d", len(rules))
	}

	api := rules[1]
	if api.Capacity != 20 {
		t.Errorf("api: want capacity 20 (burst), got %g", api.Capacity)
	}
	if want := 100.0 / 60; api.RefillRate != want {
		t.Errorf("api: want refill %g/s, got %g", want, api.RefillRate)
	}
	if api.KeyHeader != "X-API-Key" {
		t.Errorf("api: want key header X-API-Key, got %q", api.KeyHeader)
	}

	if rules[0].Capacity != 5 {
		t.Errorf("login: burst not set, want capacity = limit = 5, got %g", rules[0].Capacity)
	}
}

func TestParseRulesErrors(t *testing.T) {
	tests := []struct {
		name string
		yaml string
		want string
	}{
		{"empty", "rules: []", "no rules defined"},
		{"missing name", "rules:\n- key: ip\n  limit: 1\n  per: 1s", "name is required"},
		{"duplicate name", "rules:\n- {name: a, key: ip, limit: 1, per: 1s}\n- {name: a, key: ip, limit: 1, per: 1s}", "used more than once"},
		{"zero limit", "rules:\n- {name: a, key: ip, limit: 0, per: 1s}", "limit must be greater than 0"},
		{"bad per", "rules:\n- {name: a, key: ip, limit: 1, per: soon}", "per must be a duration"},
		{"missing per", "rules:\n- {name: a, key: ip, limit: 1}", "per must be a duration"},
		{"bad key", "rules:\n- {name: a, key: user, limit: 1, per: 1s}", "key must be"},
		{"empty header key", "rules:\n- {name: a, key: 'header:', limit: 1, per: 1s}", "key must be"},
		{"path and prefix", "rules:\n- {name: a, key: ip, limit: 1, per: 1s, match: {path: /a, path_prefix: /b}}", "not both"},
		{"typo in field", "rules:\n- {name: a, key: ip, limt: 1, per: 1s}", "limt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseRules([]byte(tt.yaml))
			if err == nil {
				t.Fatalf("want error containing %q, got nil", tt.want)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("want error containing %q, got %q", tt.want, err)
			}
		})
	}
}

func TestSelectRule(t *testing.T) {
	rules, err := LoadRules("rules.yaml")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		method   string
		path     string
		apiKey   string
		wantRule string
		wantKey  string
	}{
		{"login POST", "POST", "/login", "", "login", "192.0.2.1"},
		{"login GET falls to default", "GET", "/login", "", "default", "192.0.2.1"},
		{"login subpath is not exact", "POST", "/login/reset", "", "default", "192.0.2.1"},
		{"api with key", "GET", "/api/users", "abc123", "api", "abc123"},
		{"api without key falls to default", "GET", "/api/users", "", "default", "192.0.2.1"},
		{"anything else", "GET", "/", "", "default", "192.0.2.1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			if tt.apiKey != "" {
				req.Header.Set("X-API-Key", tt.apiKey)
			}

			rule, key, ok := SelectRule(rules, req)
			if !ok {
				t.Fatal("no rule matched")
			}
			if rule.Name != tt.wantRule || key != tt.wantKey {
				t.Fatalf("got rule %q key %q, want rule %q key %q", rule.Name, key, tt.wantRule, tt.wantKey)
			}
		})
	}
}

func TestSelectRuleNoMatch(t *testing.T) {
	rules, err := ParseRules([]byte("rules:\n- {name: a, key: ip, limit: 1, per: 1s, match: {path: /only}}"))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, ok := SelectRule(rules, httptest.NewRequest("GET", "/other", nil)); ok {
		t.Fatal("want no rule to match /other")
	}
}
