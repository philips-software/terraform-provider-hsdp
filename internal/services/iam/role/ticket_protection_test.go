package role

import "testing"

func TestCheckTicketProtection(t *testing.T) {
	cases := []struct {
		name             string
		ticketProtection bool
		toRemove         []string
		wantErr          bool
	}{
		{"protection on, unrelated removal", true, []string{"DATAITEM.READ"}, false},
		{"protection on, no removals", true, nil, false},
		{"protection on, CLIENT.SCOPES removed", true, []string{"DATAITEM.READ", ticketProtectedPermission}, true},
		{"protection off, CLIENT.SCOPES removed", false, []string{ticketProtectedPermission}, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := checkTicketProtection(tc.ticketProtection, tc.toRemove)
			if tc.wantErr && err == nil {
				t.Fatalf("expected an error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}
