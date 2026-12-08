package awsfetch

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os/exec"
	"strings"

	"github.com/segfaultshade/agentproof/internal/solver"
)

// FetchRolePolicies uses AWS CLI read-only calls, never reads credential values.
func FetchRolePolicies(role string) ([]solver.Policy, error) {
	out, err := exec.Command("aws", "iam", "list-role-policies", "--role-name", role, "--output", "json").Output()
	if err != nil {
		return nil, fmt.Errorf("list-role-policies: %w", err)
	}
	var listed struct{ PolicyNames []string }
	if err := json.Unmarshal(out, &listed); err != nil {
		return nil, err
	}
	var policies []solver.Policy
	for _, name := range listed.PolicyNames {
		out, err := exec.Command("aws", "iam", "get-role-policy", "--role-name", role, "--policy-name", name, "--output", "json").Output()
		if err != nil {
			return nil, err
		}
		var doc struct {
			PolicyDocument string
		}
		if err := json.Unmarshal(out, &doc); err != nil {
			return nil, err
		}
		decoded, err := url.QueryUnescape(doc.PolicyDocument)
		if err != nil {
			decoded = doc.PolicyDocument
		}
		var p solver.Policy
		if err := json.Unmarshal([]byte(strings.TrimSpace(decoded)), &p); err != nil {
			return nil, err
		}
		policies = append(policies, p)
	}
	return policies, nil
}
