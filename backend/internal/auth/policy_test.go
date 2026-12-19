package auth

import "testing"

func TestCanAccessMasterCabinet(t *testing.T) {
	tests := []struct {
		role string
		want bool
	}{
		{role: "admin", want: true},
		{role: "master", want: true},
		{role: "client", want: false},
		{role: "", want: false},
		{role: "unknown", want: false},
	}

	for _, tt := range tests {
		user := Identity{
			Role: tt.role,
		}

		got := CanAccessMasterCabinet(user)

		if got != tt.want {
			t.Errorf(
				"role %q: got %t, want %t",
				tt.role,
				got,
				tt.want,
			)
		}
	}
}
