package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	EmploymentSignupInfoReq struct {
		g.Meta `method:"post" path:"/employment/signup/info" auth:"true" security:"jwt" tags:"司机" summary:"用工签约信息"`
		*jwt.Payload
		RegionID string `json:"regionID" valid:"required" description:"区域编号"`
	}
	EmploymentSignupInfoRes struct {
		EmploymentType  string  `json:"employmentType"  description:"用工类型；FULL_TIME=全职，PART_TIME=兼职"`
		CommissionRatio float64 `json:"commissionRatio" description:"抽成比例；单位：百分比/单"`
		CommissionFee   float64 `json:"commissionFee"   description:"抽成费用；单位：元/单"`
		ExpiredAt       string  `json:"expiredAt"       description:"到期时间"`
		Status          string  `json:"status"          description:"状态；SIGNED=已签约，UNSIGNED=未签约，EXPIRED=已过期"`
	}
)
