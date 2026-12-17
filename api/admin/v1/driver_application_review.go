package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	DriverApplicationReviewReq struct {
		g.Meta `method:"post" path:"/driver/application/review" auth:"true" security:"jwt" tags:"管理员" summary:"司机入驻申请审核"`
		*jwt.Payload
		ApplicationID string `json:"applicationID" valid:"required"                                   description:"申请编号"`
		Status        string `json:"status"        valid:"required|in:APPROVED,REJECTED"              description:"状态；APPROVED=已通过，REJECTED=已驳回"`
		RejectReason  string `json:"rejectReason"  valid:"required-if:status,REJECTED|max-length:100" description:"驳回原因"`
	}
	DriverApplicationReviewRes struct{}
)
