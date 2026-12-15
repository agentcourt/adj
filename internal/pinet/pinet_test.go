package pinet

import "testing"

func TestIsolatedNetwork(t *testing.T) {
	got, err := IsolatedNetwork("http://127.0.0.1:41000/mcp", "http://127.0.0.1:42000/v1", "http://127.0.0.1:41000/other")
	if err != nil {
		t.Fatalf("IsolatedNetwork: %v", err)
	}
	if want := "pasta:-4,-o,127.0.0.1,-T,41000,-T,42000"; got != want {
		t.Fatalf("network = %q, want %q", got, want)
	}
	for _, endpoint := range []string{"http://localhost:41000/mcp", "http://10.0.0.2:41000/mcp", "http://127.0.0.1/mcp"} {
		if _, err := IsolatedNetwork(endpoint); err == nil {
			t.Fatalf("IsolatedNetwork(%q) returned no error", endpoint)
		}
	}
	if _, err := IsolatedNetwork(); err == nil {
		t.Fatalf("IsolatedNetwork() returned no error")
	}
}
