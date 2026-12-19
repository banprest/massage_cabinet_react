package auth

import "slices"

func CanAccessMasterCabinet(user Identity) bool {
	return slices.Contains([]string{"admin", "master"}, user.Role)
}
