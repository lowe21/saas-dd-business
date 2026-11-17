package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderCancelReq struct {
		g.Meta `method:"post" path:"/order/cancel" auth:"true" security:"jwt" tags:"用户" summary:"取消订单"`
		*jwt.Payload
		OrderID      string `json:"orderID"      valid:"required"                description:"订单编号"`
		CancelReason string `json:"cancelReason" valid:"required|max-length:100" description:"取消原因"`
	}
	OrderCancelRes struct {
		CancelCountLeft int                   `json:"cancelCountLeft" description:"剩余取消次数"`
		FeeDetails      []*OrderCancelFeeItem `json:"feeDetails"      description:"费用明细"`
		TotalAmount     float64               `json:"totalAmount"     description:"总金额；单位：元"`
	}
	OrderCancelFeeItem struct {
		FeeCode     string  `json:"feeCode"     description:"费用编码"`
		FeeName     string  `json:"feeName"     description:"费用名称"`
		FeeDescribe string  `json:"feeDescribe" description:"费用描述"`
		FeeAmount   float64 `json:"feeAmount"   description:"费用金额；单位：元"`
	}
)
