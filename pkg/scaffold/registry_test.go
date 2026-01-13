package scaffold

import "testing"

func TestHandlerInfosIncludesDefaults(t *testing.T) {
	infos := HandlerInfos()

	expected := map[string]bool{
		"helm":      false,
		"helm-oci":  false,
		"manifests": false,
	}

	for _, info := range infos {
		if _, ok := expected[info.Type]; ok {
			expected[info.Type] = true
		}
	}

	for key, seen := range expected {
		if !seen {
			t.Fatalf("handler type %s not registered", key)
		}
	}
}
