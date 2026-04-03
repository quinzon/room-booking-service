package domain

type AccessToken struct {
	Value string
}

type AuthenticatedUser struct {
	UserID string
	Role   UserRole
}
