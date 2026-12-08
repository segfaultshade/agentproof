package solver

import "strings"

type Statement struct {
	Effect   string   `json:"Effect"`
	Action   []string `json:"Action"`
	Resource []string `json:"Resource"`
}

type Policy struct {
	Version   string      `json:"Version"`
	Statement []Statement `json:"Statement"`
}

type Decision struct {
	Allowed bool
	Reason  string
}

// Evaluate: explicit deny wins, implicit deny default, all layers must allow.
func Evaluate(layers []Policy, action, resource string) Decision {
	for _, p := range layers {
		for _, s := range p.Statement {
			if strings.EqualFold(s.Effect, "Deny") && matchAny(s.Action, action) && matchAny(s.Resource, resource) {
				return Decision{false, "explicit deny"}
			}
		}
	}
	for _, p := range layers {
		allowed := false
		for _, s := range p.Statement {
			if strings.EqualFold(s.Effect, "Allow") && matchAny(s.Action, action) && matchAny(s.Resource, resource) {
				allowed = true
			}
		}
		if !allowed {
			return Decision{false, "implicit deny in layer"}
		}
	}
	return Decision{true, "allowed by all layers"}
}

func matchAny(patterns []string, value string) bool {
	if len(patterns) == 0 {
		return true
	}
	for _, p := range patterns {
		if match(p, value) {
			return true
		}
	}
	return false
}

func match(pattern, value string) bool {
	pattern = strings.ToLower(pattern)
	value = strings.ToLower(value)
	if pattern == "*" || pattern == value {
		return true
	}
	if strings.HasSuffix(pattern, "*") {
		return strings.HasPrefix(value, strings.TrimSuffix(pattern, "*"))
	}
	return false
}
