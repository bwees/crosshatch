package dtos

type Permission string

const PermissionAdmin Permission = "admin"

func (Permission) Values() []Permission { return []Permission{PermissionAdmin} }

type LoginDto struct {
	Username string `json:"username" minLength:"1"`
	Password string `json:"password" minLength:"1"`
}

type CreateUserDto struct {
	Username string `json:"username" minLength:"1"`
	Password string `json:"password" minLength:"8"`
	IsAdmin  bool   `json:"isAdmin,omitzero"`
}

type DeleteUserDto struct {
	ID   string `path:"id"`
	User UserDto
}

// UserDto is also the signed-in user of a request.
type UserDto struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	IsAdmin  bool   `json:"isAdmin"`
}

func (u UserDto) Can(permission string) bool {
	return permission == string(PermissionAdmin) && u.IsAdmin
}

type CurrentUserDto struct {
	User UserDto
}

type LogoutDto struct {
	Token string `cookie:"session"`
}

type SetupStatusDto struct {
	SetupRequired bool `json:"setupRequired"`
}
