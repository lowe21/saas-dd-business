package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	EmploymentSignupReq struct {
		g.Meta `method:"post" path:"/employment/signup" auth:"true" security:"jwt" tags:"司机" summary:"用工签约"`
		*jwt.Payload
		EmploymentID string `json:"employmentID" valid:"required"       description:"用工编号"`
		Months       int    `json:"months"       valid:"required|min:1" description:"月数"`
	}
	EmploymentSignupRes struct {
		TotalFee float64 `json:"totalFee" description:"总费用；单位：元"`
		PayInfo  string  `json:"payInfo"  description:"支付信息"`
	}
)
