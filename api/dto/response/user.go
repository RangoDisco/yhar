package response

import "github.com/rangodisco/yhar/api/models"

type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

func NewUser(u *models.User) *User {
	return &User{
		ID:       u.ID,
		Username: u.Username,
	}
}
