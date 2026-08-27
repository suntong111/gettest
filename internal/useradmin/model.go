package useradmin

type User struct {
	UserID        string  `json:"userId"`
	Username      string  `json:"username"`
	RoleID        *string `json:"roleId"`
	RoleName      *string `json:"rolename"`
	Nickname      *string `json:"nickname"`
	Telephone     *string `json:"telphone"`
	CreateTime    *string `json:"createTime"`
	ModifyTime    *string `json:"modifyTime"`
	LastLoginTime *string `json:"lastLoginTime"`
}

type UserInput struct {
	UserID    string `json:"userId"`
	Username  string `json:"username" binding:"required"`
	Password  string `json:"password"`
	RoleID    string `json:"roleId" binding:"required"`
	Nickname  string `json:"nickname" binding:"required"`
	Telephone string `json:"telphone" binding:"required"`
}

type Role struct {
	RoleID     string   `json:"roleId"`
	RoleName   string   `json:"rolename"`
	Desc       *string  `json:"desc"`
	RightIDs   []string `json:"rightId"`
	CreateTime *string  `json:"createTime"`
	ModifyTime *string  `json:"modifyTime"`
}

type RoleInput struct {
	RoleID   string   `json:"roleId"`
	RoleName string   `json:"rolename" binding:"required"`
	Desc     string   `json:"desc"`
	RightIDs []string `json:"rightId" binding:"required"`
}

type Right struct {
	RightID    *string `json:"rightId"`
	RightName  *string `json:"rightname"`
	ParentID   *string `json:"parentId"`
	URL        *string `json:"url"`
	CreateTime *string `json:"createTime"`
	ModifyTime *string `json:"modifyTime"`
}
