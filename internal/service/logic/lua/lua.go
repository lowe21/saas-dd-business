package lua

import (
	"saas-dd-business/internal/service"
)

func init() {
	service.RegisterLua(&Lua{})
}

type Lua struct{}
