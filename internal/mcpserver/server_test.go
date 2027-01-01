package mcpserver

import (
	"bytes"
	"strings"
	"testing"
)

func TestMCPScan(t *testing.T) {
	in := strings.NewReader(
		"{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"initialize\"}\n" +
			"{\"jsonrpc\":\"2.0\",\"id\":2,\"method\":\"tools/list\"}\n" +
			"{\"jsonrpc\":\"2.0\",\"id\":3,\"method\":\"tools/call\",\"params\":{\"name\":\"agentproof_scan\",\"arguments\":{\"config\":\"../../testdata/mcp.json\",\"policy\":\"../../testdata/policy.json\"}}}\n")
	var out bytes.Buffer
	if err := Serve(in, &out); err != nil {
		t.Fatal(err)
	}
	s := out.String()
	for _, want := range []string{"agentproof_scan", "blast_radius_before", "85", "blast_radius_after"} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q in %s", want, s)
		}
	}
}
