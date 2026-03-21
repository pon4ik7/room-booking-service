package auth

import "fmt"

const (
	AdminRole = "admin"
	UserRole  = "user"

	AdminUserID = "00000000-0000-0000-0000-000000000001"
	UserUserID  = "00000000-0000-0000-0000-000000000002"
)

func FixedUserIDByRole(role string) (string, error) {
	switch role {
	case AdminRole:
		return AdminUserID, nil
	case UserRole:
		return UserUserID, nil
	default:
		return "", fmt.Errorf("unsupported role: %s", role)
	}
}
