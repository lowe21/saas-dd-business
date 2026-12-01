package constant

import (
	"time"
)

const (
	GeoIdleDriverKey                = "geo:idle:driver"
	GeoIdleDriverRadius             = 5
	LbsParseCoordinatesKey          = "lbs:parse:coordinates"
	LbsDirectionCyclingKey          = "lbs:direction:cycling"
	LbsDirectionDrivingKey          = "lbs:direction:driving"
	RegionFenceKey                  = "region:fence"
	BillingEstimateTTL              = 10 * time.Minute
	UserDailyOrderCancelLimit       = 5
	UserDailyFriendOrderCreateLimit = 5
	UserUrgentContactLimit          = 3
	DriverLocationKey               = "driver:location"
	DriverLocationTTL               = time.Minute
	DriverDailyOrderCancelLimit     = 3
	OrderBillingKey                 = "order:billing"
	OrderDispatchLimit              = 50
	OrderDispatchLease              = 10 * time.Second
	OrderDispatchTimeout            = 15 * time.Minute
	OrderDispatchRetryDelay         = 3 * time.Second
	OrderDispatchFallbackDelay      = 30 * time.Second
)

// 身份类型
const (
	IdentityTypeUser   = "USER"   // 用户
	IdentityTypeDriver = "DRIVER" // 司机
	IdentityTypeAdmin  = "ADMIN"  // 管理员
	IdentityTypeSystem = "SYSTEM" // 系统
)

// 路线规划策略
const (
	DirectionPolicyDefault       = "DEFAULT"        // 默认
	DirectionPolicyShortDistance = "SHORT_DISTANCE" // 距离最短
	DirectionPolicyLeastDuration = "LEAST_DURATION" // 时长最少
)

// 用户状态
const (
	UserStatusNormal   = "NORMAL"   // 正常
	UserStatusDisabled = "DISABLED" // 已禁用
)

// 用户设置项
const (
	UserSettingItemFriendHelpCall  = "FRIEND_HELP_CALL" // 朋友帮我叫代驾
	UserSettingItemTravelRecording = "TRAVEL_RECORDING" // 行程录音
	UserSettingItemTravelSharing   = "TRAVEL_SHARING"   // 行程共享
)

// 司机状态
const (
	DriverStatusUnjoined = "UNJOINED" // 未入驻
	DriverStatusNormal   = "NORMAL"   // 正常
	DriverStatusDisabled = "DISABLED" // 已禁用
)

// 司机入驻申请状态
const (
	DriverApplicationStatusReviewing = "REVIEWING" // 审核中
	DriverApplicationStatusApproved  = "APPROVED"  // 已通过
	DriverApplicationStatusRejected  = "REJECTED"  // 已驳回
)

// 司机工作状态
const (
	DriverWorkStatusIdle               = "IDLE"                // 空闲
	DriverWorkStatusWaitingAccept      = "WAITING_ACCEPT"      // 等待接单
	DriverWorkStatusAccepted           = "ACCEPTED"            // 已接单
	DriverWorkStatusGoingOrigin        = "GOING_ORIGIN"        // 前往出发地
	DriverWorkStatusArrivedOrigin      = "ARRIVED_ORIGIN"      // 到达出发地
	DriverWorkStatusWaiting            = "WAITING"             // 等候中
	DriverWorkStatusDriving            = "DRIVING"             // 行驶中
	DriverWorkStatusWaitingMidway      = "WAITING_MIDWAY"      // 中途等候
	DriverWorkStatusArrivedDestination = "ARRIVED_DESTINATION" // 到达目的地
)

// 订单类型
const (
	OrderTypeMyself = "MYSELF" // 给自己叫
	OrderTypeFriend = "FRIEND" // 帮朋友叫
)

// 订单状态
const (
	OrderStatusCreated            = "CREATED"             // 已下单
	OrderStatusDispatching        = "DISPATCHING"         // 派单中
	OrderStatusAccepted           = "ACCEPTED"            // 已接单
	OrderStatusGoingOrigin        = "GOING_ORIGIN"        // 前往出发地
	OrderStatusArrivedOrigin      = "ARRIVED_ORIGIN"      // 到达出发地
	OrderStatusWaiting            = "WAITING"             // 等候中
	OrderStatusDriving            = "DRIVING"             // 行驶中
	OrderStatusWaitingMidway      = "WAITING_MIDWAY"      // 中途等候
	OrderStatusArrivedDestination = "ARRIVED_DESTINATION" // 到达目的地
	OrderStatusUnpaid             = "UNPAID"              // 未支付
	OrderStatusPaid               = "PAID"                // 已支付
	OrderStatusCancelled          = "CANCELLED"           // 已取消
	OrderStatusOngoing            = "ONGOING"             // 进行中
	OrderStatusCompleted          = "COMPLETED"           // 已完成
)

// 派单策略
const (
	OrderDispatchPolicySYSTEM = "SYSTEM" // 系统派单
	OrderDispatchPolicyMIXED  = "MIXED"  // 混合派单
	OrderDispatchPolicyGRAB   = "GRAB"   // 抢单
)

// 派单司机状态
const (
	OrderDispatchDriverStatusNotified = "NOTIFIED" // 已通知
	OrderDispatchDriverStatusExpired  = "EXPIRED"  // 已过期
)

// 订单等待类型
const (
	OrderWaitingTypeStarted = "STARTED" // 开始等候
	OrderWaitingTypeEnded   = "ENDED"   // 结束等候
)

// 支付类型
const (
	PaymentTypeOrderer   = "ORDERER"   // 下单人支付
	PaymentTypePassenger = "PASSENGER" // 乘车人支付
)

// 支付方式
const (
	PaymentMethodOnline  = "ONLINE"  // 线上支付
	PaymentMethodOffline = "OFFLINE" // 线下支付
)

// 取消类型
const (
	CancelTypeUser   = "USER"   // 用户取消
	CancelTypeDriver = "DRIVER" // 司机取消
	CancelTypeAdmin  = "ADMIN"  // 后台取消
	CancelTypeSystem = "SYSTEM" // 系统取消
)

// 费用编码
const (
	FeeCodeStartingFee = "STARTING_FEE" // 起步价
	FeeCodeMileageFee  = "MILEAGE_FEE"  // 里程费
	FeeCodeDurationFee = "DURATION_FEE" // 时长费
	FeeCodeWaitingFee  = "WAITING_FEE"  // 等候费
)
