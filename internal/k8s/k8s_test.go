package k8s

import "testing"

func TestDangerous(t *testing.T) {
	got := Dangerous([]Rule{{Verbs: []string{"get"}, Resources: []string{"pods"}}, {Verbs: []string{"*"}, Resources: []string{"secrets"}}})
	if len(got) != 1 {
		t.Fatalf("expected 1, got %v", got)
	}
}
