package dto

type (
	NoticeDriverOrderAcceptIn struct {
		DriverID           string `json:"driverID"`           // 司机编号
		OrderID            string `json:"orderID"`            // 订单编号
		OriginAddress      string `json:"originAddress"`      // 出发地
		DestinationAddress string `json:"destinationAddress"` // 目的地
	}
	NoticeDriverOrderAcceptOut struct{}
)

type (
	NoticeDriverOrderGrabIn struct {
		DriverID           string `json:"driverID"`           // 司机编号
		OrderID            string `json:"orderID"`            // 订单编号
		OriginAddress      string `json:"originAddress"`      // 出发地
		DestinationAddress string `json:"destinationAddress"` // 目的地
	}
	NoticeDriverOrderGrabOut struct{}
)

type (
	NoticeDriverOrderStatusChangedIn struct {
		DriverID     string `json:"driverID"`               // 司机编号
		OrderID      string `json:"orderID"`                // 订单编号
		Status       string `json:"status"`                 // 状态；ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=已到达出发地，WAITING=等候中，DRIVING=行驶中，WAITING_MIDWAY=中途等候，ARRIVED_DESTINATION=已到达目的地，UNPAID=未支付，CANCELLED=已取消
		CancelType   string `json:"cancelType,omitempty"`   // 取消类型；DRIVER=司机取消，ADMIN=后台取消，SYSTEM=系统取消
		CancelReason string `json:"cancelReason,omitempty"` // 取消原因
	}
	NoticeDriverOrderStatusChangedOut struct{}
)

type (
	NoticeUserOrderStatusChangedIn struct {
		UserID       string `json:"userID"`                 // 用户编号
		OrderID      string `json:"orderID"`                // 订单编号
		Status       string `json:"status"`                 // 状态；ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=已到达出发地，WAITING=等候中，DRIVING=行驶中，WAITING_MIDWAY=中途等候，ARRIVED_DESTINATION=已到达目的地，UNPAID=未支付，CANCELLED=已取消
		CancelType   string `json:"cancelType,omitempty"`   // 取消类型；DRIVER=司机取消，ADMIN=后台取消，SYSTEM=系统取消
		CancelReason string `json:"cancelReason,omitempty"` // 取消原因
	}
	NoticeUserOrderStatusChangedOut struct{}
)
