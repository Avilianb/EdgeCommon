package nodeconfigs

import "testing"

func TestHTTP3PolicyInitDefaultsPort(t *testing.T) {
	policy := NewHTTP3Policy()
	policy.Port = 0
	if err := policy.Init(); err != nil {
		t.Fatal(err)
	}
	if policy.Port != DefaultHTTP3Port {
		t.Fatalf("expected default port %d, got %d", DefaultHTTP3Port, policy.Port)
	}
}

func TestHTTP3PolicyInitRejectsInvalidPort(t *testing.T) {
	policy := NewHTTP3Policy()
	policy.Port = 65536
	if err := policy.Init(); err == nil {
		t.Fatal("expected invalid port error")
	}
}
