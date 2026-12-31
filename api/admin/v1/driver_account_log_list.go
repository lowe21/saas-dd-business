package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	DriverAccountLogListReq struct {
		g.Meta `method:"post" path:"/driver/account/log/list" auth:"true" security:"jwt" tags:"管理员" summary:"司机账户日志列表"`
		*jwt.Payload
		DriverID string `json:"driverID" valid:"required"     description:"司机编号"`
		PageNo   int    `json:"pageNo"   valid:"min:1"        description:"页码" default:"1"`
		PageSize int    `json:"pageSize" valid:"between:1,50" description:"每页条数" default:"10"`
	}
	DriverAccountLogListRes struct {
		List       []*DriverAccountLogItem `json:"list"       description:"列表"`
		TotalCount int                     `json:"totalCount" description:"总数"`
	}
	DriverAccountLogItem struct {
		OperatorID   string  `json:"operatorID"   description:"操作人编号"`
		OperatorType string  `json:"operatorType" description:"操作人类型；DRIVER=司机，ADMIN=管理员，SYSTEM=系统"`
		OperatorName string  `json:"operatorName" description:"操作人名称"`
		Type         string  `json:"type"         description:"类型；BALANCE_RECHARGE=余额充值，ORDER_COMMISSION=订单抽成"`
		Amount       float64 `json:"amount"       description:"金额；单位：元"`
		Describe     string  `json:"describe"     description:"描述"`
		RelatedID    string  `json:"relatedID"    description:"关联编号"`
		CreatedAt    string  `json:"createdAt"    description:"创建时间"`
	}
)
