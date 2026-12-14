// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package engws

import (
	"context"
	"strings"
	"testing"
)

// The publication check resolves with the engine's registry default: a
// CUE_REGISTRY of prefix routes only routes another module to no registry,
// so its publication is unknown. The context is cancelled, so even a
// resolver that routes the module somewhere opens no connection.
// Mutation: resolving with CUE's own default (modconfig.NewResolver(nil))
// routes the module to the public registry and fails this test.
// TRLC-LINKS: REQ-EMG-068, REQ-EMG-047
func TestPublicationCheckUsesNoPublicDefault(t *testing.T) {
	t.Setenv("CUE_REGISTRY", "other.example=127.0.0.1:1+insecure")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	state, why := NewCUERegistry().Published(ctx, "models.atlas.example/shared-edge@v0", "v0.1.0")
	if state != PublicationUnknown || !strings.Contains(why, "to no registry") {
		t.Errorf("an unrouted module is %v (%q), want unknown with no registry", state, why)
	}
}
