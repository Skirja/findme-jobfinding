package domain_test

import (
	"testing"

	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
)

// TC-NOTIF-901: the six notification types of the SRS, and nothing else.
func TestTC_NOTIF_901_Types(t *testing.T) {
	for _, ty := range []domain.Type{
		domain.TypeApplicationStatus, domain.TypeJobAlert, domain.TypeMessage,
		domain.TypeSystem, domain.TypePayment, domain.TypeOrganizationVerified,
	} {
		if !ty.Valid() {
			t.Fatalf("%q must be valid", ty)
		}
	}
	for _, ty := range []domain.Type{"", "welcome", "APPLICATION_STATUS"} {
		if ty.Valid() {
			t.Fatalf("%q must be invalid", ty)
		}
	}
}

// TC-NOTIF-907: every toggle is on by default; a type toggle gates its
// type, payment and organization_verified have no toggle, and a patch
// changes only the fields it carries.
func TestTC_NOTIF_907_Preferences(t *testing.T) {
	p := domain.DefaultPreferences()
	if !p.EmailNotifications || !p.ApplicationStatus || !p.JobAlerts || !p.Messages || !p.System {
		t.Fatalf("defaults = %+v, want all true", p)
	}
	off := false
	p = p.Apply(domain.PreferencesPatch{System: &off, JobAlerts: &off})
	if p.System || p.JobAlerts || !p.EmailNotifications || !p.ApplicationStatus || !p.Messages {
		t.Fatalf("patched = %+v", p)
	}
	cases := map[domain.Type]bool{
		domain.TypeSystem:               false,
		domain.TypeJobAlert:             false,
		domain.TypeApplicationStatus:    true,
		domain.TypeMessage:              true,
		domain.TypePayment:              true,
		domain.TypeOrganizationVerified: true,
	}
	for ty, want := range cases {
		if got := p.Allows(ty); got != want {
			t.Fatalf("Allows(%q) = %v, want %v", ty, got, want)
		}
	}
	none := domain.Preferences{}
	if !none.Allows(domain.TypePayment) || !none.Allows(domain.TypeOrganizationVerified) {
		t.Fatal("payment and organization_verified are always delivered in-app")
	}
}
