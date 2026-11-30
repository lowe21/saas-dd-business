package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderListReq struct {
		g.Meta `method:"post" path:"/order/list" auth:"true" security:"jwt" tags:"用户" summary:"订单列表"`
		*jwt.Payload
		StartAt  string `json:"startAt"  valid:"required-with:endAt|date-format:Y-m-d|before-equal:endAt"    description:"开始时间"`
		EndAt    string `json:"endAt"    valid:"required-with:startAt|date-format:Y-m-d|after-equal:startAt" description:"结束时间"`
		Status   string `json:"status"   valid:"in:ONGOING,COMPLETED,CANCELLED"                              description:"状态；ONGOING=进行中，COMPLETED=已完成，CANCELLED=已取消"`
		PageNo   int    `json:"pageNo"   valid:"min:1"                                                       description:"页码" default:"1"`
		PageSize int    `json:"pageSize" valid:"between:1,50"                                                description:"每页条数" default:"10"`
	}
	OrderListRes struct {
		List       []*OrderItem `json:"list"       description:"列表"`
		TotalCount int          `json:"totalCount" description:"总数"`
	}
	OrderItem struct {
		OrderID            string  `json:"orderID"            description:"订单编号"`
		OriginAddress      string  `json:"originAddress"      description:"出发地"`
		DestinationAddress string  `json:"destinationAddress" description:"目的地"`
		TotalAmount        float64 `json:"totalAmount"        description:"总金额；单位：元"`
		Status             string  `json:"status"             description:"状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=已到达出发地，WAITING=等候中，DRIVING=行驶中，WAITING_MIDWAY=中途等候，ARRIVED_DESTINATION=已到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消"`
		CreatedAt          string  `json:"createdAt"          description:"创建时间"`
	}
)
