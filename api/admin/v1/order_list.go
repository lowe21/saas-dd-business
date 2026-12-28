package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderListReq struct {
		g.Meta `method:"post" path:"/order/list" auth:"true" security:"jwt" tags:"管理员" summary:"订单列表"`
		*jwt.Payload
		StartAt     string `json:"startAt"     valid:"required-with:endAt|date-format:Y-m-d|before-equal:endAt"    description:"开始时间"`
		EndAt       string `json:"endAt"       valid:"required-with:startAt|date-format:Y-m-d|after-equal:startAt" description:"结束时间"`
		Keyword     string `json:"keyword"     valid:""                                                            description:"订单编号/名称/手机号码"`
		OrderType   string `json:"orderType"   valid:"in:MYSELF,FRIEND"                                            description:"订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫"`
		OrderSource string `json:"orderSource" valid:"in:USER,DRIVER,ADMIN,CHANNEL"                                description:"订单来源；USER=用户下单，DRIVER=司机下单，ADMIN=后台下单，CHANNEL=渠道订单"`
		RegionID    string `json:"regionID"    valid:""                                                            description:"区域编号"`
		Status      string `json:"status"      valid:"in:DISPATCHING,ONGOING,UNPAID,COMPLETED,CANCELLED"           description:"状态；DISPATCHING=派单中，ONGOING=进行中，UNPAID=未支付，COMPLETED=已完成，CANCELLED=已取消"`
		PageNo      int    `json:"pageNo"      valid:"min:1"                                                       description:"页码" default:"1"`
		PageSize    int    `json:"pageSize"    valid:"between:1,50"                                                description:"每页条数" default:"10"`
	}
	OrderListRes struct {
		List       []*OrderItem `json:"list"       description:"列表"`
		TotalCount int          `json:"totalCount" description:"总数"`
	}
	OrderItem struct {
		OrderID            string  `json:"orderID"            description:"订单编号"`
		OrderType          string  `json:"orderType"          description:"订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫"`
		OrderSource        string  `json:"orderSource"        description:"订单来源；USER=用户下单，DRIVER=司机下单，ADMIN=后台下单，CHANNEL=渠道订单"`
		RegionName         string  `json:"regionName"         description:"区域名称"`
		UserPhoneNumber    string  `json:"userPhoneNumber"    description:"用户手机号码"`
		UserName           string  `json:"userName"           description:"用户名称"`
		OriginAddress      string  `json:"originAddress"      description:"出发地"`
		DestinationAddress string  `json:"destinationAddress" description:"目的地"`
		DriverPhoneNumber  string  `json:"driverPhoneNumber"  description:"司机手机号码"`
		DriverName         string  `json:"driverName"         description:"司机名称"`
		TotalAmount        float64 `json:"totalAmount"        description:"总金额；单位：元"`
		Status             string  `json:"status"             description:"状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消"`
		CreatedAt          string  `json:"createdAt"          description:"创建时间"`
	}
)
