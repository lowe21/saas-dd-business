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
	NoticeDriverOrderCancelledIn struct {
		DriverID     string `json:"driverID"`     // 司机编号
		OrderID      string `json:"orderID"`      // 订单编号
		CancelType   string `json:"cancelType"`   // 取消类型；USER=用户取消，ADMIN=后台取消
		CancelReason string `json:"cancelReason"` // 取消原因
	}
	NoticeDriverOrderCancelledOut struct{}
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
	NoticeUserOrderCancelledIn struct {
		UserID       string `json:"userID"`        // 司机编号
		OrderID      string `json:"orderID"`       // 订单编号
		CancelType   string `json:"cancelType"`    // 取消类型；DRIVER=司机取消，ADMIN=后台取消，SYSTEM=系统取消
		CancelReason string `json:"originAddress"` // 取消原因
	}
	NoticeUserOrderCancelledOut struct{}
)
