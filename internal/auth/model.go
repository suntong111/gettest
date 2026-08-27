package auth

type LoginRequest struct {
	Username string `json:"username" binding:"required,min=3,max=20"`
	Password string `json:"password" binding:"required,min=6,max=20"`
}

type User struct {
	UserID      string
	Username    string
	PasswordMD5 string
	RoleID      *string
	RoleName    *string
	RightString *string
}

type Menu struct {
	Name     string `json:"name"`
	URL      string `json:"url"`
	Icon     string `json:"icon"`
	Children []Menu `json:"children,omitempty"`
}
