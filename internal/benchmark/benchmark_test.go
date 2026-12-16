package benchmark

import "testing"

func TestRunSeedCorpus(t *testing.T) {
	r, err := Run("../../benchmark/scenarios")
	if err != nil {
		t.Fatal(err)
	}
	if r.Scenarios != 10 {
		t.Fatalf("scenarios=%d want 10", r.Scenarios)
	}
	if r.Precision != 1 || r.Recall != 1 {
		t.Fatalf("P=%v R=%v TP=%d FP=%d FN=%d", r.Precision, r.Recall, r.TP, r.FP, r.FN)
	}
}
