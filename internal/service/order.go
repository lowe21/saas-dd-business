// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"saas-dd-business/internal/service/dto"
)

type (
	IOrder interface {
		// AcceptByDriver 接单
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.OrderID: 订单编号
		//   - in.Longitude: 经度
		//   - in.Latitude: 纬度
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		AcceptByDriver(ctx context.Context, in *dto.OrderAcceptByDriverIn) (out *dto.OrderAcceptByDriverOut, err error)
		// ArrivedDestinationByDriver 到达目的地
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.OrderID: 订单编号
		//   - in.Longitude: 经度
		//   - in.Latitude: 纬度
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		ArrivedDestinationByDriver(ctx context.Context, in *dto.OrderArrivedDestinationByDriverIn) (out *dto.OrderArrivedDestinationByDriverOut, err error)
		// ArrivedOriginByDriver 到达出发地
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.OrderID: 订单编号
		//   - in.Longitude: 经度
		//   - in.Latitude: 纬度
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		ArrivedOriginByDriver(ctx context.Context, in *dto.OrderArrivedOriginByDriverIn) (out *dto.OrderArrivedOriginByDriverOut, err error)
		// Billing 订单计费
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		Billing(ctx context.Context, in *dto.OrderBillingIn) (out *dto.OrderBillingOut, err error)
		// BillingCalculate 订单计费计算
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//   - in.DrivingMileage: 行驶里程；单位：米
		//   - in.Now: 当前时间
		//
		// 返回:
		//   - out.DrivingMileage: 行驶里程；单位：米
		//   - out.DrivingDuration: 行驶时长；单位：秒
		//   - out.WaitingDuration: 等候时长；单位：秒
		//   - out.FeeDetails: 费用明细
		//   - out.TotalAmount: 总金额；单位：元
		//   - out.Version: 版本
		//   - err: 错误
		BillingCalculate(ctx context.Context, in *dto.OrderBillingCalculateIn) (out *dto.OrderBillingCalculateOut, err error)
		// BillingInfo 订单计费信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out.RuleDetails: 规则明细
		//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
		//   - out.DrivingMileage: 行驶里程；单位：米
		//   - out.DrivingDuration: 行驶时长；单位：秒
		//   - out.WaitingDuration: 等候时长；单位：秒
		//   - out.FeeDetails: 费用明细
		//   - out.TotalAmount: 总金额；单位：元
		//   - out.Status: 状态；NOT_STARTED=未计费，IN_PROGRESS=计费中，FINISHED=计费结束
		//   - out.Version: 版本
		//   - err: 错误
		BillingInfo(ctx context.Context, in *dto.OrderBillingInfoIn) (out *dto.OrderBillingInfoOut, err error)
		// BillingInfoByAdmin 订单计费信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out.DrivingMileage: 行驶里程；单位：公里
		//   - out.DrivingDuration: 行驶时长；单位：分钟
		//   - out.WaitingDuration: 等候时长；单位：分钟
		//   - out.FeeDetails: 费用明细
		//   - out.TotalAmount: 总金额；单位：元
		//   - out.Status: 状态；NOT_STARTED=未计费，IN_PROGRESS=计费中，FINISHED=计费结束
		//   - err: 错误
		BillingInfoByAdmin(ctx context.Context, in *dto.OrderBillingInfoByAdminIn) (out *dto.OrderBillingInfoByAdminOut, err error)
		// BillingInfoByDriver 订单计费信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out.DrivingMileage: 行驶里程；单位：公里
		//   - out.DrivingDuration: 行驶时长；单位：分钟
		//   - out.WaitingDuration: 等候时长；单位：分钟
		//   - out.FeeDetails: 费用明细
		//   - out.TotalAmount: 总金额；单位：元
		//   - err: 错误
		BillingInfoByDriver(ctx context.Context, in *dto.OrderBillingInfoByDriverIn) (out *dto.OrderBillingInfoByDriverOut, err error)
		// BillingInfoByUser 订单计费信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.UserID: 用户编号
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out.DrivingMileage: 行驶里程；单位：公里
		//   - out.DrivingDuration: 行驶时长；单位：分钟
		//   - out.WaitingDuration: 等候时长；单位：分钟
		//   - out.FeeDetails: 费用明细
		//   - out.TotalAmount: 总金额；单位：元
		//   - err: 错误
		BillingInfoByUser(ctx context.Context, in *dto.OrderBillingInfoByUserIn) (out *dto.OrderBillingInfoByUserOut, err error)
		// BillingSchedule 订单计费调度
		//
		// 参数:
		//   - ctx: 上下文
		//   - in: 无
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		BillingSchedule(ctx context.Context, _ *dto.OrderBillingScheduleIn) (out *dto.OrderBillingScheduleOut, err error)
		// BillingScheduleInfo 订单计费调度信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out.NextAt: 下次时间
		//   - out.Version: 版本
		//   - err: 错误
		BillingScheduleInfo(ctx context.Context, in *dto.OrderBillingScheduleInfoIn) (out *dto.OrderBillingScheduleInfoOut, err error)
		// BillingScheduleInfoOrNil 订单计费调度信息，不存在则返回nil
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out.NextAt: 下次时间
		//   - out.Version: 版本
		//   - err: 错误
		BillingScheduleInfoOrNil(ctx context.Context, in *dto.OrderBillingScheduleInfoIn) (out *dto.OrderBillingScheduleInfoOut, err error)
		// CancelByDriver 取消订单
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.OrderID: 订单编号
		//   - in.OrderIDSuffix: 订单编号后四位
		//   - in.CancelReason: 取消原因
		//
		// 返回:
		//   - out.CancelCountLeft: 剩余取消次数
		//   - err: 错误
		CancelByDriver(ctx context.Context, in *dto.OrderCancelByDriverIn) (out *dto.OrderCancelByDriverOut, err error)
		// CancelBySystem 取消订单
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//   - in.CancelReason: 取消原因
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		CancelBySystem(ctx context.Context, in *dto.OrderCancelBySystemIn) (out *dto.OrderCancelBySystemOut, err error)
		// CancelByUser 取消订单
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.UserID: 用户编号
		//   - in.OrderID: 订单编号
		//   - in.CancelReason: 取消原因
		//
		// 返回:
		//   - out.FeeDetails: 费用明细
		//   - out.TotalAmount: 总金额；单位：元
		//   - out.CancelCountLeft: 剩余取消次数
		//   - err: 错误
		CancelByUser(ctx context.Context, in *dto.OrderCancelByUserIn) (out *dto.OrderCancelByUserOut, err error)
		// CancelInfoByDriver 取消订单信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out.CancelCountLeft: 剩余取消次数
		//   - err: 错误
		CancelInfoByDriver(ctx context.Context, in *dto.OrderCancelInfoByDriverIn) (out *dto.OrderCancelInfoByDriverOut, err error)
		// CancelInfoByUser 取消订单信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.UserID: 用户编号
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out.FeeDetails: 费用明细
		//   - out.TotalAmount: 总金额；单位：元
		//   - out.CancelCountLeft: 剩余取消次数
		//   - err: 错误
		CancelInfoByUser(ctx context.Context, in *dto.OrderCancelInfoByUserIn) (out *dto.OrderCancelInfoByUserOut, err error)
		// CheckCancelByDriver 检查取消订单
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.Status: 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		CheckCancelByDriver(_ context.Context, in *dto.OrderCheckCancelByDriverIn) (out *dto.OrderCheckCancelByDriverOut, err error)
		// CheckCancelByUser 检查取消订单
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.Status: 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		CheckCancelByUser(_ context.Context, in *dto.OrderCheckCancelByUserIn) (out *dto.OrderCheckCancelByUserOut, err error)
		// CommissionInfo 订单抽成信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out.CommissionRatio: 抽成比例；单位：百分比/单
		//   - out.CommissionFee: 抽成费用；单位：元/单
		//   - out.ExtraCommissionRatio: 额外抽成比例；单位：百分比/单
		//   - out.ExtraCommissionFee: 额外抽成费用；单位：元/单
		//   - out.CommissionAmount: 抽成金额；单位：元
		//   - out.Version: 版本
		//   - err: 错误
		CommissionInfo(ctx context.Context, in *dto.OrderCommissionInfoIn) (out *dto.OrderCommissionInfoOut, err error)
		// CommissionInfoByAdmin 订单抽成信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out.CommissionRatio: 抽成比例；单位：百分比/单
		//   - out.CommissionFee: 抽成费用；单位：元/单
		//   - out.ExtraCommissionRatio: 额外抽成比例；单位：百分比/单
		//   - out.ExtraCommissionFee: 额外抽成费用；单位：元/单
		//   - out.CommissionAmount: 抽成金额；单位：元
		//   - err: 错误
		CommissionInfoByAdmin(ctx context.Context, in *dto.OrderCommissionInfoByAdminIn) (out *dto.OrderCommissionInfoByAdminOut, err error)
		// ConfirmFeeByDriver 确认订单费用
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.OrderID: 订单编号
		//   - in.FrontPhoto: 车辆前面照片
		//   - in.BackPhoto: 车辆后面照片
		//   - in.LeftPhoto: 车辆左侧照片
		//   - in.RightPhoto: 车辆右侧照片
		//   - in.PlatePhoto: 车牌照片
		//   - in.VinPhoto: 车架号照片
		//   - in.DashboardPhoto: 仪表照片
		//   - in.InteriorPhoto: 内饰照片
		//   - in.TrunkPhoto: 后备箱照片
		//   - in.OtherFee: 其他费用；单位：元
		//   - in.FeeDescribe: 费用描述
		//   - in.PaymentMethod: 支付方式；ONLINE=线上支付，OFFLINE=线下支付
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		ConfirmFeeByDriver(ctx context.Context, in *dto.OrderConfirmFeeByDriverIn) (out *dto.OrderConfirmFeeByDriverOut, err error)
		// CreateByAdmin 下单
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.AdminID: 管理员编号
		//   - in.RegionID: 区域编号
		//   - in.ModeID: 模式编号
		//   - in.UserPhoneNumber: 用户手机号码
		//   - in.OriginAddress: 出发地
		//   - in.OriginLongitude: 出发地经度
		//   - in.OriginLatitude: 出发地纬度
		//   - in.DestinationAddress: 目的地
		//   - in.DestinationLongitude: 目的地经度
		//   - in.DestinationLatitude: 目的地纬度
		//   - in.EstimateID: 预估编号
		//   - in.DispatchPolicy: 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
		//
		// 返回:
		//   - out.OrderID: 订单编号
		//   - err: 错误
		CreateByAdmin(ctx context.Context, in *dto.OrderCreateByAdminIn) (out *dto.OrderCreateByAdminOut, err error)
		// CreateByUser 下单
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.UserID: 用户编号
		//   - in.OrderType: 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
		//   - in.PassengerPhoneNumber: 乘车人手机号码
		//   - in.OriginAddress: 出发地
		//   - in.OriginLongitude: 出发地经度
		//   - in.OriginLatitude: 出发地纬度
		//   - in.DestinationAddress: 目的地
		//   - in.DestinationLongitude: 目的地经度
		//   - in.DestinationLatitude: 目的地纬度
		//   - in.EstimateID: 预估编号
		//   - in.PaymentType: 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
		//
		// 返回:
		//   - out.OrderID: 订单编号
		//   - err: 错误
		CreateByUser(ctx context.Context, in *dto.OrderCreateByUserIn) (out *dto.OrderCreateByUserOut, err error)
		// CreatePrepareByAdmin 下单准备
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.Admin: 管理员编号
		//   - in.UserPhoneNumber: 用户手机号码
		//   - in.OriginAddress: 出发地
		//   - in.OriginLongitude: 出发地经度
		//   - in.OriginLatitude: 出发地纬度
		//   - in.DestinationAddress: 目的地
		//   - in.DestinationLongitude: 目的地经度
		//   - in.DestinationLatitude: 目的地纬度
		//   - in.EstimateID: 预估编号
		//   - in.Now: 当前时间
		//
		// 返回:
		//   - out.UserID: 用户编号
		//   - out.OrdererID: 下单人编号
		//   - out.OrdererPhoneNumber: 下单人手机号码
		//   - out.OrdererName: 下单人名称
		//   - out.PassengerID: 乘车人编号
		//   - out.PassengerPhoneNumber: 乘车人手机号码
		//   - out.PassengerName: 乘车人名称
		//   - err: 错误
		CreatePrepareByAdmin(ctx context.Context, in *dto.OrderCreatePrepareByAdminIn) (out *dto.OrderCreatePrepareByAdminOut, err error)
		// CreatePrepareByUser 下单准备
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.UserID: 用户编号
		//   - in.OrderType: 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
		//   - in.PassengerPhoneNumber: 乘车人手机号码
		//   - in.OriginAddress: 出发地
		//   - in.OriginLongitude: 出发地经度
		//   - in.OriginLatitude: 出发地纬度
		//   - in.DestinationAddress: 目的地
		//   - in.DestinationLongitude: 目的地经度
		//   - in.DestinationLatitude: 目的地纬度
		//   - in.EstimateID: 预估编号
		//   - in.PaymentType: 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
		//   - in.Now: 当前时间
		//
		// 返回:
		//   - out.UserID: 用户编号
		//   - out.OrdererID: 下单人编号
		//   - out.OrdererPhoneNumber: 下单人手机号码
		//   - out.OrdererName: 下单人名称
		//   - out.PassengerID: 乘车人编号
		//   - out.PassengerPhoneNumber: 乘车人手机号码
		//   - out.PassengerName: 乘车人名称
		//   - out.PaymentType: 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
		//   - err: 错误
		CreatePrepareByUser(ctx context.Context, in *dto.OrderCreatePrepareByUserIn) (out *dto.OrderCreatePrepareByUserOut, err error)
		// DispatchByGrab 抢单
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//   - in.Version: 版本
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		DispatchByGrab(ctx context.Context, in *dto.OrderDispatchByGrabIn) (out *dto.OrderDispatchByGrabOut, err error)
		// DispatchByMixed 混合派单
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//   - in.Version: 版本
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		DispatchByMixed(ctx context.Context, in *dto.OrderDispatchByMixedIn) (out *dto.OrderDispatchByMixedOut, err error)
		// DispatchBySystem 系统派单
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//   - in.Version: 版本
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		DispatchBySystem(ctx context.Context, in *dto.OrderDispatchBySystemIn) (out *dto.OrderDispatchBySystemOut, err error)
		// DispatchFail 派单失败
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//   - in.Version: 版本
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		DispatchFail(ctx context.Context, in *dto.OrderDispatchFailIn) (out *dto.OrderDispatchFailOut, err error)
		// DispatchFinish 派单结束
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		DispatchFinish(ctx context.Context, in *dto.OrderDispatchFinishIn) (out *dto.OrderDispatchFinishOut, err error)
		// DispatchSchedule 派单调度
		//
		// 参数:
		//   - ctx: 上下文
		//   - in: 无
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		DispatchSchedule(ctx context.Context, _ *dto.OrderDispatchScheduleIn) (out *dto.OrderDispatchScheduleOut, err error)
		// DispatchScheduleInfo 派单调度信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out.DispatchPolicy: 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
		//   - out.Round: 轮次
		//   - out.NextAt: 下次时间
		//   - out.DeadlineAt: 截止时间
		//   - out.Version: 版本
		//   - err: 错误
		DispatchScheduleInfo(ctx context.Context, in *dto.OrderDispatchScheduleInfoIn) (out *dto.OrderDispatchScheduleInfoOut, err error)
		// DispatchScheduleInfoOrNil 派单调度信息，不存在则返回nil
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out.DispatchPolicy: 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
		//   - out.Round: 轮次
		//   - out.NextAt: 下次时间
		//   - out.DeadlineAt: 截止时间
		//   - out.Version: 版本
		//   - err: 错误
		DispatchScheduleInfoOrNil(ctx context.Context, in *dto.OrderDispatchScheduleInfoIn) (out *dto.OrderDispatchScheduleInfoOut, err error)
		// DrivingByDriver 行驶
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.OrderID: 订单编号
		//   - in.FrontPhoto: 车辆前面照片
		//   - in.BackPhoto: 车辆后面照片
		//   - in.LeftPhoto: 车辆左侧照片
		//   - in.RightPhoto: 车辆右侧照片
		//   - in.PlatePhoto: 车牌照片
		//   - in.VinPhoto: 车架号照片
		//   - in.DashboardPhoto: 仪表照片
		//   - in.InteriorPhoto: 内饰照片
		//   - in.TrunkPhoto: 后备箱照片
		//   - in.Longitude: 经度
		//   - in.Latitude: 纬度
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		DrivingByDriver(ctx context.Context, in *dto.OrderDrivingByDriverIn) (out *dto.OrderDrivingByDriverOut, err error)
		// Estimate 订单预估
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OriginAddress: 出发地
		//   - in.OriginLongitude: 出发地经度
		//   - in.OriginLatitude: 出发地纬度
		//   - in.DestinationAddress: 目的地
		//   - in.DestinationLongitude: 目的地经度
		//   - in.DestinationLatitude: 目的地纬度
		//
		// 返回:
		//   - out.EstimateID: 预估编号
		//   - out.EstimateMileage: 预估里程；单位：公里
		//   - out.EstimateDuration: 预估时长；单位：分钟
		//   - out.EstimateDetails: 预估明细
		//   - out.EstimateAmount: 预估金额；单位：元
		//   - err: 错误
		Estimate(ctx context.Context, in *dto.OrderEstimateIn) (out *dto.OrderEstimateOut, err error)
		// EstimateInfo 订单预估信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.EstimateID: 预估编号
		//
		// 返回:
		//   - out.RegionID: 区域编号
		//   - out.OriginAddress: 出发地
		//   - out.OriginLongitude: 出发地经度
		//   - out.OriginLatitude: 出发地纬度
		//   - out.DestinationAddress: 目的地
		//   - out.DestinationLongitude: 目的地经度
		//   - out.DestinationLatitude: 目的地纬度
		//   - out.ModeID: 模式编号
		//   - out.RuleDetails: 规则明细
		//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
		//   - out.EstimateMileage: 预估里程；单位：公里
		//   - out.EstimateDuration: 预估时长；单位：分钟
		//   - out.EstimateDetails: 预估明细
		//   - out.EstimateAmount: 预估金额；单位：元
		//   - out.CreatedAt: 创建时间
		//   - out.Version: 版本
		//   - err: 错误
		EstimateInfo(ctx context.Context, in *dto.OrderEstimateInfoIn) (out *dto.OrderEstimateInfoOut, err error)
		// EstimateInfoOrNil 订单预估信息，不存在则返回nil
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.EstimateID: 预估编号
		//
		// 返回:
		//   - out.RegionID: 区域编号
		//   - out.OriginAddress: 出发地
		//   - out.OriginLongitude: 出发地经度
		//   - out.OriginLatitude: 出发地纬度
		//   - out.DestinationAddress: 目的地
		//   - out.DestinationLongitude: 目的地经度
		//   - out.DestinationLatitude: 目的地纬度
		//   - out.ModeID: 模式编号
		//   - out.RuleDetails: 规则明细
		//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
		//   - out.EstimateMileage: 预估里程；单位：公里
		//   - out.EstimateDuration: 预估时长；单位：分钟
		//   - out.EstimateDetails: 预估明细
		//   - out.EstimateAmount: 预估金额；单位：元
		//   - out.CreatedAt: 创建时间
		//   - out.Version: 版本
		//   - err: 错误
		EstimateInfoOrNil(ctx context.Context, in *dto.OrderEstimateInfoIn) (out *dto.OrderEstimateInfoOut, err error)
		// EstimateInfoByAdmin 订单预估信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.EstimateID: 预估编号
		//
		// 返回:
		//   - out.EstimateMileage: 预估里程；单位：公里
		//   - out.EstimateDuration: 预估时长；单位：分钟
		//   - out.EstimateDetails: 预估明细
		//   - out.EstimateAmount: 预估金额；单位：元
		//   - err: 错误
		EstimateInfoByAdmin(ctx context.Context, in *dto.OrderEstimateInfoByAdminIn) (out *dto.OrderEstimateInfoByAdminOut, err error)
		// GoingOriginByDriver 前往出发地
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.OrderID: 订单编号
		//   - in.Longitude: 经度
		//   - in.Latitude: 纬度
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		GoingOriginByDriver(ctx context.Context, in *dto.OrderGoingOriginByDriverIn) (out *dto.OrderGoingOriginByDriverOut, err error)
		// Info 订单信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out.OrderType: 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
		//   - out.OrderSource: 订单来源；USER=用户下单，DRIVER=司机下单，ADMIN=后台下单，CHANNEL=渠道订单
		//   - out.RegionID: 区域编号
		//   - out.UserID: 用户编号
		//   - out.OrdererPhoneNumber: 下单人手机号码
		//   - out.OrdererName: 下单人名称
		//   - out.PassengerPhoneNumber: 乘车人手机号码
		//   - out.PassengerName: 乘车人名称
		//   - out.OriginAddress: 出发地
		//   - out.OriginLongitude: 出发地经度
		//   - out.OriginLatitude: 出发地纬度
		//   - out.DestinationAddress: 目的地
		//   - out.DestinationLongitude: 目的地经度
		//   - out.DestinationLatitude: 目的地纬度
		//   - out.EndAddress: 结束地
		//   - out.EndLongitude: 结束地经度
		//   - out.EndLatitude: 结束地纬度
		//   - out.EstimateID: 预估编号
		//   - out.ModeID: 模式编号
		//   - out.DispatchPolicy: 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
		//   - out.DriverID: 司机编号
		//   - out.DriverPhoneNumber: 司机手机号码
		//   - out.DriverName: 司机名称
		//   - out.PaymentType: 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
		//   - out.PaymentMethod: 支付方式；ONLINE=线上支付，OFFLINE=下线支付
		//   - out.PaymentAmount: 支付金额；单位：元
		//   - out.OrderAmount: 订单金额；单位：元
		//   - out.TotalAmount: 总金额；单位：元
		//   - out.IsInRegion: 是否区域内下单
		//   - out.IsEvaluate: 是否已评价
		//   - out.IsInvoice: 是否已开票
		//   - out.Status: 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
		//   - out.CancelType: 取消类型；USER=用户取消，DRIVER=司机取消，ADMIN=管理员取消，SYSTEM=系统取消
		//   - out.CancelReason: 取消原因
		//   - out.DispatchingAt: 派单时间
		//   - out.AcceptedAt: 接单时间
		//   - out.GoingOriginAt: 前往出发地时间
		//   - out.ArrivedOriginAt: 到达出发地时间
		//   - out.WaitingAt: 等候时间
		//   - out.DrivingAt: 行驶时间
		//   - out.ArrivedDestinationAt: 到达目的地时间
		//   - out.PaidAt: 支付时间
		//   - out.CancelledAt: 取消时间
		//   - out.CreatedAt: 创建时间
		//   - out.Version: 版本
		//   - err: 错误
		Info(ctx context.Context, in *dto.OrderInfoIn) (out *dto.OrderInfoOut, err error)
		// InfoOrNil 订单信息，不存在则返回nil
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out.OrderType: 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
		//   - out.OrderSource: 订单来源；USER=用户下单，DRIVER=司机下单，ADMIN=后台下单，CHANNEL=渠道订单
		//   - out.RegionID: 区域编号
		//   - out.UserID: 用户编号
		//   - out.OrdererPhoneNumber: 下单人手机号码
		//   - out.OrdererName: 下单人名称
		//   - out.PassengerPhoneNumber: 乘车人手机号码
		//   - out.PassengerName: 乘车人名称
		//   - out.OriginAddress: 出发地
		//   - out.OriginLongitude: 出发地经度
		//   - out.OriginLatitude: 出发地纬度
		//   - out.DestinationAddress: 目的地
		//   - out.DestinationLongitude: 目的地经度
		//   - out.DestinationLatitude: 目的地纬度
		//   - out.EndAddress: 结束地
		//   - out.EndLongitude: 结束地经度
		//   - out.EndLatitude: 结束地纬度
		//   - out.EstimateID: 预估编号
		//   - out.ModeID: 模式编号
		//   - out.DispatchPolicy: 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
		//   - out.DriverID: 司机编号
		//   - out.DriverPhoneNumber: 司机手机号码
		//   - out.DriverName: 司机名称
		//   - out.PaymentType: 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
		//   - out.PaymentMethod: 支付方式；ONLINE=线上支付，OFFLINE=下线支付
		//   - out.PaymentAmount: 支付金额；单位：元
		//   - out.OrderAmount: 订单金额；单位：元
		//   - out.TotalAmount: 总金额；单位：元
		//   - out.IsInRegion: 是否区域内下单
		//   - out.IsEvaluate: 是否已评价
		//   - out.IsInvoice: 是否已开票
		//   - out.Status: 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
		//   - out.CancelType: 取消类型；USER=用户取消，DRIVER=司机取消，ADMIN=管理员取消，SYSTEM=系统取消
		//   - out.CancelReason: 取消原因
		//   - out.DispatchingAt: 派单时间
		//   - out.AcceptedAt: 接单时间
		//   - out.GoingOriginAt: 前往出发地时间
		//   - out.ArrivedOriginAt: 到达出发地时间
		//   - out.WaitingAt: 等候时间
		//   - out.DrivingAt: 行驶时间
		//   - out.ArrivedDestinationAt: 到达目的地时间
		//   - out.PaidAt: 支付时间
		//   - out.CancelledAt: 取消时间
		//   - out.CreatedAt: 创建时间
		//   - out.Version: 版本
		//   - err: 错误
		InfoOrNil(ctx context.Context, in *dto.OrderInfoIn) (out *dto.OrderInfoOut, err error)
		// InfoByAdmin 订单信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out.OrderType: 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
		//   - out.OrderSource: 订单来源；USER=用户下单，DRIVER=司机下单，ADMIN=后台下单，CHANNEL=渠道订单
		//   - out.RegionName: 区域名称
		//   - out.OrdererPhoneNumber: 下单人手机号码
		//   - out.OrdererName: 下单人名称
		//   - out.PassengerPhoneNumber: 乘车人手机号码
		//   - out.PassengerName: 乘车人名称
		//   - out.OriginAddress: 出发地
		//   - out.OriginLongitude: 出发地经度
		//   - out.OriginLatitude: 出发地纬度
		//   - out.DestinationAddress: 目的地
		//   - out.DestinationLongitude: 目的地经度
		//   - out.DestinationLatitude: 目的地纬度
		//   - out.EndAddress: 结束地
		//   - out.EndLongitude: 结束地经度
		//   - out.EndLatitude: 结束地纬度
		//   - out.EstimateID: 预估编号
		//   - out.ModeName: 模式名称
		//   - out.DispatchPolicy: 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
		//   - out.DriverPhoneNumber: 司机手机号码
		//   - out.DriverName: 司机名称
		//   - out.PaymentType: 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
		//   - out.PaymentMethod: 支付方式；ONLINE=线上支付，OFFLINE=线下支付
		//   - out.PaymentAmount: 支付金额；单位：元
		//   - out.OrderAmount: 订单金额；单位：元
		//   - out.TotalAmount: 总金额；单位：元
		//   - out.IsEvaluate: 是否已评价
		//   - out.IsInvoice: 是否已开票
		//   - out.Status: 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
		//   - out.CancelType: 取消类型；USER=用户取消，DRIVER=司机取消，ADMIN=后台取消，SYSTEM=系统取消
		//   - out.CancelReason: 取消原因
		//   - out.DispatchingAt: 派单时间
		//   - out.AcceptedAt: 接单时间
		//   - out.GoingOriginAt: 前往出发地时间
		//   - out.ArrivedOriginAt: 到达出发地时间
		//   - out.WaitingAt: 等候时间
		//   - out.DrivingAt: 行驶时间
		//   - out.ArrivedDestinationAt: 到达目的地时间
		//   - out.PaidAt: 支付时间
		//   - out.CancelledAt: 取消时间
		//   - out.CreatedAt: 创建时间
		//   - err: 错误
		InfoByAdmin(ctx context.Context, in *dto.OrderInfoByAdminIn) (out *dto.OrderInfoByAdminOut, err error)
		// InfoByDriver 订单信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out.UserID: 用户编号
		//   - out.UserPhoneNumber: 用户手机号码
		//   - out.UserName: 用户名称
		//   - out.OriginAddress: 出发地
		//   - out.OriginLongitude: 出发地经度
		//   - out.OriginLatitude: 出发地纬度
		//   - out.DestinationAddress: 目的地
		//   - out.DestinationLongitude: 目的地经度
		//   - out.DestinationLatitude: 目的地纬度
		//   - out.EndAddress: 结束地
		//   - out.EndLongitude: 结束地经度
		//   - out.EndLatitude: 结束地纬度
		//   - out.ModeID: 模式编号
		//   - out.PaymentMethod: 支付方式；ONLINE=线上支付，OFFLINE=线下支付
		//   - out.PaymentAmount: 支付金额；单位：元
		//   - out.OrderAmount: 订单金额；单位：元
		//   - out.TotalAmount: 总金额；单位：元
		//   - out.Status: 状态；ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
		//   - out.CancelType: 取消类型；USER=用户取消，DRIVER=司机取消，ADMIN=后台取消，SYSTEM=系统取消
		//   - out.CancelReason: 取消原因
		//   - out.PaidAt: 支付时间
		//   - out.CancelledAt: 取消时间
		//   - out.CreatedAt: 创建时间
		//   - out.Version: 版本
		//   - err: 错误
		InfoByDriver(ctx context.Context, in *dto.OrderInfoByDriverIn) (out *dto.OrderInfoByDriverOut, err error)
		// InfoByUser 订单信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.UserID: 用户编号
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out.OriginAddress: 出发地
		//   - out.OriginLongitude: 出发地经度
		//   - out.OriginLatitude: 出发地纬度
		//   - out.DestinationAddress: 目的地
		//   - out.DestinationLongitude: 目的地经度
		//   - out.DestinationLatitude: 目的地纬度
		//   - out.EndAddress: 结束地
		//   - out.EndLongitude: 结束地经度
		//   - out.EndLatitude: 结束地纬度
		//   - out.DriverID: 司机编号
		//   - out.DriverName: 司机名称
		//   - out.PaymentMethod: 支付方式；ONLINE=线上支付，OFFLINE=线下支付
		//   - out.PaymentAmount: 支付金额；单位：元
		//   - out.OrderAmount: 订单金额；单位：元
		//   - out.TotalAmount: 总金额；单位：元
		//   - out.IsEvaluate: 是否已评价
		//   - out.IsInvoice: 是否已开票
		//   - out.Status: 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
		//   - out.PaidAt: 支付时间
		//   - out.CancelledAt: 取消时间
		//   - out.CreatedAt: 创建时间
		//   - out.Version: 版本
		//   - err: 错误
		InfoByUser(ctx context.Context, in *dto.OrderInfoByUserIn) (out *dto.OrderInfoByUserOut, err error)
		// ListByAdmin 订单列表
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.StartAt: 开始时间
		//   - in.EndAt: 结束时间
		//   - in.Keyword: 订单编号/名称/手机号码
		//   - in.OrderType: 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
		//   - in.OrderSource: 订单来源；USER=用户下单，DRIVER=司机下单，ADMIN=后台下单，CHANNEL=渠道订单
		//   - in.RegionID: 区域编号
		//   - in.Status: 状态；DISPATCHING=派单中，ONGOING=进行中，UNPAID=未支付，COMPLETED=已完成，CANCELLED=已取消
		//   - in.PageNo: 页码
		//   - in.PageSize: 每页条数
		//
		// 返回:
		//   - out.List: 列表
		//   - out.TotalCount: 总数
		//   - err: 错误
		ListByAdmin(ctx context.Context, in *dto.OrderListByAdminIn) (out *dto.OrderListByAdminOut, err error)
		// ListByDriver 订单列表
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.StartAt: 开始时间
		//   - in.EndAt: 结束时间
		//   - in.Status: 状态；ONGOING=进行中，UNPAID=未支付，COMPLETED=已完成，CANCELLED=已取消
		//   - in.PageNo: 页码
		//   - in.PageSize: 每页条数
		//
		// 返回:
		//   - out.List: 列表
		//   - out.TotalCount: 总数
		//   - err: 错误
		ListByDriver(ctx context.Context, in *dto.OrderListByDriverIn) (out *dto.OrderListByDriverOut, err error)
		// ListByUser 订单列表
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.UserID: 用户编号
		//   - in.StartAt: 开始时间
		//   - in.EndAt: 结束时间
		//   - in.Status: 状态；ONGOING=进行中，COMPLETED=已完成，CANCELLED=已取消
		//   - in.PageNo: 页码
		//   - in.PageSize: 每页条数
		//
		// 返回:
		//   - out.List: 列表
		//   - out.TotalCount: 总数
		//   - err: 错误
		ListByUser(ctx context.Context, in *dto.OrderListByUserIn) (out *dto.OrderListByUserOut, err error)
		// LogList 订单日志列表
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//   - in.PageNo: 页码
		//   - in.PageSize: 每页条数
		//
		// 返回:
		//   - out.List: 列表
		//   - out.TotalCount: 总数
		//   - err: 错误
		LogList(ctx context.Context, in *dto.OrderLogListIn) (out *dto.OrderLogListOut, err error)
		// ModeDetails 订单模式详情
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.ModeID: 模式编号
		//   - in.RegionID: 区域编号
		//   - in.Time: 时间
		//
		// 返回:
		//   - out.RuleItem: 规则项
		//   - out.RuleDetails: 规则明细
		//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
		//   - out.DispatchPolicy: 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
		//   - err: 错误
		ModeDetails(ctx context.Context, in *dto.OrderModeDetailsIn) (out *dto.OrderModeDetailsOut, err error)
		// ModeInfo 订单模式信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.ModeID: 模式编号
		//
		// 返回:
		//   - out.RegionID: 区域编号
		//   - out.ModeName: 模式名称
		//   - out.RuleDetails: 规则明细
		//   - out.ExtraCommissions: 额外抽成
		//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
		//   - out.DispatchPolicy: 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
		//   - out.IsUploadAroundPhoto: 是否上传车辆四周照片
		//   - out.IsUploadPlatePhoto: 是否上传车牌照片
		//   - out.IsUploadVinPhoto: 是否上传车架号照片
		//   - out.IsUploadDashboardPhoto: 是否上传仪表照片
		//   - out.IsUploadInteriorPhoto: 是否上传内饰照片
		//   - out.IsUploadTrunkPhoto: 是否上传后备箱照片
		//   - out.IsDefault: 是否默认
		//   - out.Status: 状态；true=启用，false=禁用
		//   - out.Version: 版本
		//   - err: 错误
		ModeInfo(ctx context.Context, in *dto.OrderModeInfoIn) (out *dto.OrderModeInfoOut, err error)
		// ModeInfoOrNil 订单模式信息，不存在则返回nil
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.ModeID: 模式编号
		//
		// 返回:
		//   - out.RegionID: 区域编号
		//   - out.ModeName: 模式名称
		//   - out.RuleDetails: 规则明细
		//   - out.ExtraCommissions: 额外抽成
		//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
		//   - out.DispatchPolicy: 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
		//   - out.IsUploadAroundPhoto: 是否上传车辆四周照片
		//   - out.IsUploadPlatePhoto: 是否上传车牌照片
		//   - out.IsUploadVinPhoto: 是否上传车架号照片
		//   - out.IsUploadDashboardPhoto: 是否上传仪表照片
		//   - out.IsUploadInteriorPhoto: 是否上传内饰照片
		//   - out.IsUploadTrunkPhoto: 是否上传后备箱照片
		//   - out.IsDefault: 是否默认
		//   - out.Status: 状态；true=启用，false=禁用
		//   - out.Version: 版本
		//   - err: 错误
		ModeInfoOrNil(ctx context.Context, in *dto.OrderModeInfoIn) (out *dto.OrderModeInfoOut, err error)
		// ModelOption 订单模式选项
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.RegionID: 区域编号
		//
		// 返回:
		//   - out.Option: 选项
		//   - err: 错误
		ModelOption(ctx context.Context, in *dto.OrderModeOptionIn) (out *dto.OrderModeOptionOut, err error)
		// ModeRuleItem 订单模式规则项
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.RuleDetails: 规则明细
		//   - in.Time: 时间
		//
		// 返回:
		//   - out.RuleItem: 规则项
		//   - err: 错误
		ModeRuleItem(_ context.Context, in *dto.OrderModeRuleItemIn) (out *dto.OrderModeRuleItemOut, err error)
		// PendingAcceptListByDriver 待接订单列表
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//
		// 返回:
		//   - out.List: 列表
		//   - err: 错误
		PendingAcceptListByDriver(ctx context.Context, in *dto.OrderPendingAcceptListByDriverIn) (out *dto.OrderPendingAcceptListByDriverOut, err error)
		// PendingAcceptNoticeByDriver 待接订单通知
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		PendingAcceptNoticeByDriver(ctx context.Context, in *dto.OrderPendingAcceptNoticeByDriverIn) (out *dto.OrderPendingAcceptNoticeByDriverOut, err error)
		// PhotoInfo 订单照片信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out.Before: 服务前
		//   - out.After: 服务后
		//   - err: 错误
		PhotoInfo(ctx context.Context, in *dto.OrderPhotoInfoIn) (out *dto.OrderPhotoInfoOut, err error)
		// PhotoInfoByAdmin 订单照片信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out.Before: 服务前
		//   - out.After: 服务后
		//   - err: 错误
		PhotoInfoByAdmin(ctx context.Context, in *dto.OrderPhotoInfoByAdminIn) (out *dto.OrderPhotoInfoByAdminOut, err error)
		// PhotoInfoByDriver 订单照片信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out.Before: 服务前
		//   - out.After: 服务后
		//   - err: 错误
		PhotoInfoByDriver(ctx context.Context, in *dto.OrderPhotoInfoByDriverIn) (out *dto.OrderPhotoInfoByDriverOut, err error)
		// PhotoInfoByUser 订单照片信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.UserID: 用户编号
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out.Before: 服务前
		//   - out.After: 服务后
		//   - err: 错误
		PhotoInfoByUser(ctx context.Context, in *dto.OrderPhotoInfoByUserIn) (out *dto.OrderPhotoInfoByUserOut, err error)
		// RealTimeInfoByDriver 订单实时信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out.OriginAddress: 出发地
		//   - out.OriginLongitude: 出发地经度
		//   - out.OriginLatitude: 出发地纬度
		//   - out.DestinationAddress: 目的地
		//   - out.DestinationLongitude: 目的地经度
		//   - out.DestinationLatitude: 目的地纬度
		//   - out.ModeName: 模式名称
		//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
		//   - out.IsUploadAroundPhoto: 是否上传车辆四周照片
		//   - out.IsUploadPlatePhoto: 是否上传车牌照片
		//   - out.IsUploadVinPhoto: 是否上传车架号照片
		//   - out.IsUploadDashboardPhoto: 是否上传仪表照片
		//   - out.IsUploadInteriorPhoto: 是否上传内饰照片
		//   - out.IsUploadTrunkPhoto: 是否上传后备箱照片
		//   - out.TotalAmount: 总金额；单位：元
		//   - out.Status: 状态；ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
		//   - err: 错误
		RealTimeInfoByDriver(ctx context.Context, in *dto.OrderRealtimeInfoByDriverIn) (out *dto.OrderRealtimeInfoByDriverOut, err error)
		// RealTimeInfoByUser 订单实时信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.UserID: 用户编号
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out.OriginAddress: 出发地
		//   - out.OriginLongitude: 出发地经度
		//   - out.OriginLatitude: 出发地纬度
		//   - out.DestinationAddress: 目的地
		//   - out.DestinationLongitude: 目的地经度
		//   - out.DestinationLatitude: 目的地纬度
		//   - out.TotalAmount: 总金额；单位：元
		//   - out.Status: 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
		//   - out.DriverInfo: 司机信息
		//   - out.DriverLocation: 司机定位
		//   - err: 错误
		RealTimeInfoByUser(ctx context.Context, in *dto.OrderRealtimeInfoByUserIn) (out *dto.OrderRealtimeInfoByUserOut, err error)
		// RecordingListByAdmin 订单录音列表
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//   - in.UploaderType: 上传人类型；USER=用户，DRIVER=司机
		//   - in.PageNo: 页码
		//   - in.PageSize: 每页条数
		//
		// 返回:
		//   - out.List: 列表
		//   - out.TotalCount: 总数
		//   - err: 错误
		RecordingListByAdmin(ctx context.Context, in *dto.OrderRecordingListByAdminIn) (out *dto.OrderRecordingListByAdminOut, err error)
		// RecordingUploadByDriver 订单录音上传
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.OrderID: 订单编号
		//   - in.RecordingFile: 录音文件
		//   - in.RecordingDuration: 录音时长；单位：秒
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		RecordingUploadByDriver(ctx context.Context, in *dto.OrderRecordingUploadByDriverIn) (out *dto.OrderRecordingUploadByDriverOut, err error)
		// RecordingUploadByUser 订单录音上传
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.UserID: 用户编号
		//   - in.OrderID: 订单编号
		//   - in.RecordingFile: 录音文件
		//   - in.RecordingDuration: 录音时长；单位：秒
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		RecordingUploadByUser(ctx context.Context, in *dto.OrderRecordingUploadByUserIn) (out *dto.OrderRecordingUploadByUserOut, err error)
		// Track 订单轨迹
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//   - in.DriverID: 司机编号
		//   - in.Longitude: 经度
		//   - in.Latitude: 纬度
		//   - in.Timestamp: 时间戳；单位：毫秒
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		Track(ctx context.Context, in *dto.OrderTrackIn) (out *dto.OrderTrackOut, err error)
		// TrackArchive 订单轨迹归档
		//
		// 参数:
		//   - ctx: 上下文
		//   - in: 无
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		TrackArchive(ctx context.Context, _ *dto.OrderTrackArchiveIn) (out *dto.OrderTrackArchiveOut, err error)
		// TrackFinish 订单轨迹完成
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//   - in.DriverID: 司机编号
		//   - in.Longitude: 经度
		//   - in.Latitude: 纬度
		//   - in.Timestamp: 时间戳；单位：毫秒
		//
		// 返回:
		//   - out.DrivingMileage: 行驶里程；单位：米
		//   - out.Longitude: 经度
		//   - out.Latitude: 纬度
		//   - out.Timestamp: 时间戳；单位：毫秒
		//   - err: 错误
		TrackFinish(ctx context.Context, in *dto.OrderTrackFinishIn) (out *dto.OrderTrackFinishOut, err error)
		// TrackList 订单轨迹列表
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//   - in.PageNo: 页码
		//   - in.PageSize: 每页条数
		//
		// 返回:
		//   - out.List: 列表
		//   - out.TotalCount: 总数
		//   - err: 错误
		TrackList(ctx context.Context, in *dto.OrderTrackListIn) (out *dto.OrderTrackListOut, err error)
		// TrackMileage 订单轨迹里程
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//   - in.DrivingAt: 行驶时间
		//   - in.Now: 当前时间
		//
		// 返回:
		//   - out.DrivingMileage: 行驶里程；单位：米
		//   - err: 错误
		TrackMileage(ctx context.Context, in *dto.OrderTrackMileageIn) (out *dto.OrderTrackMileageOut, err error)
		// TrackRecovery 订单轨迹恢复
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//   - in.DriverID: 司机编号
		//   - in.RecoveryAt: 恢复时间
		//
		// 返回:
		//   - out.Status: 状态
		//   - err: 错误
		TrackRecovery(ctx context.Context, in *dto.OrderTrackRecoveryIn) (out *dto.OrderTrackRecoveryOut, err error)
		// TrackSync 订单轨迹同步
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out.Status: 状态
		//   - err: 错误
		TrackSync(ctx context.Context, in *dto.OrderTrackSyncIn) (out *dto.OrderTrackSyncOut, err error)
		// WaitingByDriver 等候
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.OrderID: 订单编号
		//   - in.Longitude: 经度
		//   - in.Latitude: 纬度
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		WaitingByDriver(ctx context.Context, in *dto.OrderWaitingByDriverIn) (out *dto.OrderWaitingByDriverOut, err error)
	}
)

var (
	localOrder IOrder
)

func Order() IOrder {
	if localOrder == nil {
		panic("implement not found for interface IOrder, forgot register?")
	}
	return localOrder
}

func RegisterOrder(i IOrder) {
	localOrder = i
}
