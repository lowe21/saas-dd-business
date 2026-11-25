package dto

type (
	MQOrderCancelIn struct {
		OrderID      string `json:"orderID"`      // 订单编号
		CancelReason string `json:"cancelReason"` // 取消原因
		Version      int    `json:"version"`      // 乐观锁版本号
		Delay        int64  `json:"delay"`        // 延迟；单位：毫秒
	}
	MQOrderCancelOut struct{}
)

type (
	MQOrderDispatchIn struct {
		OrderID string `json:"orderID"` // 订单编号
		Version int    `json:"version"` // 乐观锁版本号
		Delay   int64  `json:"delay"`   // 延迟；单位：毫秒
	}
	MQOrderDispatchOut struct{}
)
