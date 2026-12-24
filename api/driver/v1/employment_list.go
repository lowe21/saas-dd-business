package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	EmploymentListReq struct {
		g.Meta `method:"post" path:"/employment/list" auth:"true" security:"jwt" tags:"司机" summary:"用工列表"`
		*jwt.Payload
		RegionID string `json:"regionId" valid:"required" description:"区域编号"`
	}
	EmploymentListRes struct {
		List []*EmploymentItem `json:"list" description:"列表"`
	}
	EmploymentItem struct {
		EmploymentID    string  `json:"employmentID"    description:"用工编号"`
		EmploymentType  string  `json:"employmentType"  description:"用工类型；FULL_TIME=全职，PART_TIME=兼职"`
		MonthlyFee      float64 `json:"monthlyFee"      description:"包月费用；单位：元/月"`
		CommissionRatio float64 `json:"commissionRatio" description:"抽成比例；单位：百分比/单"`
		CommissionFee   float64 `json:"commissionFee"   description:"抽成费用；单位：元/单"`
		Status          bool    `json:"status"          description:"状态；true=启用，false=禁用"`
	}
)
