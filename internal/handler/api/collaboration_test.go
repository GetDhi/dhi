package api

import (
	"testing"

	"dhi/internal/permissions"
)

func TestCanForceLeaseOverrideRequiresCapability(t *testing.T) {
	access := permissions.SpaceAccess{
		Capabilities: permissions.Capabilities{
			OverrideLocks: false,
		},
	}
	if canForceLeaseOverride(access) {
		t.Fatal("expected lock override to require override_locks capability")
	}

	access.Capabilities.OverrideLocks = true
	if !canForceLeaseOverride(access) {
		t.Fatal("expected lock override when capability is granted")
	}
}

func TestCanForceLeaseOverrideBlocksReadOnlyAccess(t *testing.T) {
	access := permissions.SpaceAccess{
		ReadOnly: true,
		Capabilities: permissions.Capabilities{
			OverrideLocks: true,
		},
	}
	if canForceLeaseOverride(access) {
		t.Fatal("read-only access should not allow force takeover")
	}
}
