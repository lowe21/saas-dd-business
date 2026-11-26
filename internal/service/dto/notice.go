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
