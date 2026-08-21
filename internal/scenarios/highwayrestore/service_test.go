package highwayrestore_test

import (
	"reflect"
	"testing"

	"transitmesh/internal/scenarios/highwayrestore"
)

func TestLegacyHighwayRegistryPublicBehavior(t *testing.T) {
	coordinator := highwayrestore.NewCoordinator()
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Fatalf("legacy empty state panicked: %v", recovered)
		}
	}()
	if got := coordinator.ImportLegacy("region-empty", nil, "first-record"); !reflect.DeepEqual(got, []string{"first-record"}) {
		t.Fatalf("unexpected empty-state recovery result: %v", got)
	}
	if got := coordinator.ImportLegacy("region-existing", []string{"old"}, "new"); !reflect.DeepEqual(got, []string{"old", "new"}) {
		t.Fatalf("existing-state recovery result: %v", got)
	}
}
