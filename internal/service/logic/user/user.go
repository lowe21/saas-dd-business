package user

import (
	"saas-dd-business/internal/service"
)

func init() {
	service.RegisterUser(&User{})
}

type User struct{}
