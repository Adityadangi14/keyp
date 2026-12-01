package keyp

import "context"

type User struct {
	ID          string `json:"id"`
	UID         string `json:"uid"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	PhotoUrl    string `json:"photo_url"`
	Provider    string `json:"provider"`
}

type UserService interface {
	FindUserById(ctx context.Context, id string) (User, error)
	CreateUser(ctx context.Context, user User) error
}
