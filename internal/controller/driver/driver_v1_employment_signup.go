package driver

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"saas-dd-business/api/driver/v1"
)

func (c *ControllerV1) EmploymentSignup(ctx context.Context, req *v1.EmploymentSignupReq) (res *v1.EmploymentSignupRes, err error) {
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
