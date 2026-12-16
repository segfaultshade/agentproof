package benchmark

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/segfaultshade/agentproof/internal/sim"
	"github.com/segfaultshade/agentproof/internal/solver"
)

type Scenario struct {
	ID              int           `json:"id"`
	Agent           string        `json:"agent"`
	HasShell        bool          `json:"has_shell"`
	Policy          solver.Policy `json:"policy"`
	ExpectedActions []string      `json:"expected_actions"`
}

type Result struct {
	Scenarios int     `json:"scenarios"`
	TP        int     `json:"tp"`
	FP        int     `json:"fp"`
	FN        int     `json:"fn"`
	Precision float64 `json:"precision"`
	Recall    float64 `json:"recall"`
	F1        float64 `json:"f1"`
	ElapsedMS float64 `json:"elapsed_ms"`
}

func Run(dir string) (Result, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return Result{}, err
	}
	sort.Strings(files)
	start := time.Now()
	var r Result
	seen := map[string]bool{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return Result{}, err
		}
		var sc Scenario
		if err := json.Unmarshal(b, &sc); err != nil {
			return Result{}, err
		}
		canonical, _ := json.Marshal(struct {
			HasShell bool
			Policy   solver.Policy
			Expected []string
		}{sc.HasShell, sc.Policy, sc.ExpectedActions})
		sum := sha256.Sum256(canonical)
		key := hex.EncodeToString(sum[:])
		if seen[key] {
			continue
		}
		seen[key] = true
		r.Scenarios++
		expected := map[string]bool{}
		for _, a := range sc.ExpectedActions {
			expected[a] = true
		}
		found := map[string]bool{}
		for _, finding := range sim.Simulate([]solver.Policy{sc.Policy}, sc.HasShell) {
			found[finding.Action] = true
			if expected[finding.Action] {
				r.TP++
			} else {
				r.FP++
			}
		}
		for a := range expected {
			if !found[a] {
				r.FN++
			}
		}
	}
	r.ElapsedMS = float64(time.Since(start).Microseconds()) / 1000
	if r.TP+r.FP > 0 {
		r.Precision = float64(r.TP) / float64(r.TP+r.FP)
	}
	if r.TP+r.FN > 0 {
		r.Recall = float64(r.TP) / float64(r.TP+r.FN)
	}
	if r.Precision+r.Recall > 0 {
		r.F1 = 2 * r.Precision * r.Recall / (r.Precision + r.Recall)
	}
	return r, nil
}
