package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	DriverApplicationListReq struct {
		g.Meta `method:"post" path:"/driver/application/list" auth:"true" security:"jwt" tags:"管理员" summary:"司机入驻申请列表"`
		*jwt.Payload
		StartAt  string `json:"startAt"  valid:"required-with:endAt|date-format:Y-m-d|before-equal:endAt"    description:"开始时间"`
		EndAt    string `json:"endAt"    valid:"required-with:startAt|date-format:Y-m-d|after-equal:startAt" description:"结束时间"`
		Keyword  string `json:"keyword"  valid:""                                                            description:"申请编号/名称"`
		RegionID string `json:"regionID" valid:""                                                            description:"区域编号"`
		Status   string `json:"status"   valid:"in:REVIEWING,APPROVED,REJECTED"                              description:"状态；REVIEWING=审核中，APPROVED=已通过，REJECTED=已驳回"`
		PageNo   int    `json:"pageNo"   valid:"min:1"                                                       description:"页码" default:"1"`
		PageSize int    `json:"pageSize" valid:"between:1,50"                                                description:"每页条数" default:"10"`
	}
	DriverApplicationListRes struct {
		List       []*DriverApplicationItem `json:"list"       description:"列表"`
		TotalCount int                      `json:"totalCount" description:"总数"`
	}
	DriverApplicationItem struct {
		ApplicationID string `json:"applicationID" description:"申请编号"`
		RegionName    string `json:"regionName"    description:"区域名称"`
		Name          string `json:"name"          description:"名称"`
		Gender        string `json:"gender"        description:"性别；MALE=男，FEMALE=女"`
		Status        string `json:"status"        description:"状态；REVIEWING=审核中，APPROVED=已通过，REJECTED=已驳回"`
		RejectReason  string `json:"rejectReason"  description:"驳回原因"`
		CreatedAt     string `json:"createdAt"     description:"创建时间"`
	}
)
