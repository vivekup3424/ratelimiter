package main

import (
	"bytes"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

type rulesFile struct {
	Rules []ruleConfig `yaml:"rules"`
}

type ruleConfig struct {
	Name  string      `yaml:"name"`
	Match matchConfig `yaml:"match"`
	Key   string      `yaml:"key"`
	Limit int         `yaml:"limit"`
	Per   string      `yaml:"per"`
	Burst int         `yaml:"burst"`
}

type matchConfig struct {
	Path       string `yaml:"path"`
	PathPrefix string `yaml:"path_prefix"`
	Method     string `yaml:"method"`
}

type Rule struct {
	Name       string
	Path       string
	PathPrefix string
	Method     string
	KeyHeader  string
	Capacity   float64
	RefillRate float64
}

func LoadRules(path string) ([]Rule, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	rules, err := ParseRules(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return rules, nil
}

func ParseRules(data []byte) ([]Rule, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)

	var f rulesFile
	if err := dec.Decode(&f); err != nil {
		return nil, err
	}
	if len(f.Rules) == 0 {
		return nil, errors.New("no rules defined")
	}

	seen := map[string]bool{}
	rules := make([]Rule, 0, len(f.Rules))
	for i, c := range f.Rules {
		r, err := c.toRule()
		if err != nil {
			if c.Name == "" {
				return nil, fmt.Errorf("rule #%d: %w", i+1, err)
			}
			return nil, fmt.Errorf("rule %q: %w", c.Name, err)
		}
		if seen[r.Name] {
			return nil, fmt.Errorf("rule %q: name used more than once", r.Name)
		}
		seen[r.Name] = true
		rules = append(rules, r)
	}
	return rules, nil
}

func (c ruleConfig) toRule() (Rule, error) {
	if c.Name == "" {
		return Rule{}, errors.New("name is required")
	}
	if c.Match.Path != "" && c.Match.PathPrefix != "" {
		return Rule{}, errors.New("use either match.path or match.path_prefix, not both")
	}
	if c.Limit <= 0 {
		return Rule{}, errors.New("limit must be greater than 0")
	}
	per, err := time.ParseDuration(c.Per)
	if err != nil || per <= 0 {
		return Rule{}, fmt.Errorf("per must be a duration like 1s, 1m or 1h, got %q", c.Per)
	}
	if c.Burst < 0 {
		return Rule{}, errors.New("burst cannot be negative")
	}

	r := Rule{
		Name:       c.Name,
		Path:       c.Match.Path,
		PathPrefix: c.Match.PathPrefix,
		Method:     strings.ToUpper(c.Match.Method),
		Capacity:   float64(c.Limit),
		RefillRate: float64(c.Limit) / per.Seconds(),
	}
	if c.Burst > 0 {
		r.Capacity = float64(c.Burst)
	}

	switch {
	case c.Key == "ip":
	case strings.HasPrefix(c.Key, "header:") && len(c.Key) > len("header:"):
		r.KeyHeader = strings.TrimPrefix(c.Key, "header:")
	default:
		return Rule{}, fmt.Errorf(`key must be "ip" or "header:<Name>", got %q`, c.Key)
	}
	return r, nil
}

func (r Rule) Matches(req *http.Request) bool {
	if r.Method != "" && req.Method != r.Method {
		return false
	}
	if r.Path != "" && req.URL.Path != r.Path {
		return false
	}
	if r.PathPrefix != "" && !strings.HasPrefix(req.URL.Path, r.PathPrefix) {
		return false
	}
	return true
}

func (r Rule) KeyFor(req *http.Request) (string, bool) {
	if r.KeyHeader != "" {
		v := req.Header.Get(r.KeyHeader)
		return v, v != ""
	}
	return clientIP(req), true
}

func SelectRule(rules []Rule, req *http.Request) (Rule, string, bool) {
	for _, r := range rules {
		if !r.Matches(req) {
			continue
		}
		if key, ok := r.KeyFor(req); ok {
			return r, key, true
		}
	}
	return Rule{}, "", false
}

func clientIP(req *http.Request) string {
	ip, _, err := net.SplitHostPort(req.RemoteAddr)
	if err != nil {
		return req.RemoteAddr
	}
	return ip
}
