package file

import (
	"saas-dd-business/internal/service"
)

func init() {
	service.RegisterFile(&File{})
}

type File struct{}
