package constant

import (
	"time"
)

const (
	LbsDirectionCyclingKeyFormat = "%s:lbs:direction:cycling:%.5f,%.5f;%.5f,%.5f"
	LbsDirectionDrivingKeyFormat = "%s:lbs:direction:driving:%.5f,%.5f;%.5f,%.5f#%s"
	LbsParseCoordinatesKeyFormat = "%s:lbs:parse:coordinates:%.5f,%.5f"
	GeoIdleDriverKeyFormat       = "%s:geo:idle:driver:%s"
	GeoIdleDriverRadius          = 5
	RegionMaxCount               = 2
	RegionFenceKeyFormat         = "%s:region:fence:%s#%d"
	RegionLocationPointFormat    = "POINT(%.6f %.6f)"
)

const (
	AdminLoginFailMaxCount = 5
	AdminLoginLockTTL      = 15 * time.Minute
)

const (
	UserDailyOrderCancelLimit       = 5
	UserDailyFriendOrderCreateLimit = 5
	UserUrgentContactLimit          = 3
)

const (
	DriverDailyOrderCancelLimit = 3
	DriverLocationKeyFormat     = "%s:driver:location:%s"
	DriverLocationMaxFuture     = 30 * time.Second
	DriverLocationTTL           = time.Minute
	DriverAccountMinBalance     = 10.00
)

const (
	OrderEstimatePointFormat    = "%.6f,%.6f"
	OrderEstimateTTL            = 10 * time.Minute
	OrderDispatchLimit          = 100
	OrderDispatchLease          = 10 * time.Second
	OrderDispatchTimeout        = 15 * time.Minute
	OrderDispatchRetryDelay     = 3 * time.Second
	OrderDispatchFallbackDelay  = 30 * time.Second
	OrderDispatchNoticeMaxCount = 3
	OrderBillingLimit           = 100
	OrderBillingInterval        = time.Minute
	OrderBillingFallbackDelay   = 30 * time.Second
	OrderTrackKeyFormat         = "%s:order:track:{%s}"
	OrderTrackMaxGap            = 2 * time.Minute
	OrderTrackMaxFuture         = 30 * time.Second
	OrderTrackMaxSpeed          = 200.0 / 3.6
	OrderTrackTTL               = 7 * 24 * time.Hour
	OrderTrackSyncLimit         = 10
	OrderTrackArchiveLimit      = 10
	OrderTrackArchiveRetryDelay = time.Minute
	OrderTrackArchiveMaxBatches = 3
)

const (
	SMSCodeInterval        = 90 * time.Second
	SMSCodeTemplateID      = "95363"
	SMSCodeTemplateContent = "您的手机验证码：{code}，有效期{expires}分钟，请勿泄露。如非本人操作，请忽略此短信。谢谢！"
	SMSCodeExpires         = 15 * time.Minute
)

// 身份类型
const (
	IdentityTypeUser   = "USER"   // 用户
	IdentityTypeDriver = "DRIVER" // 司机
	IdentityTypeAdmin  = "ADMIN"  // 管理员
	IdentityTypeSystem = "SYSTEM" // 系统
)

// 性别类型
const (
	GenderTypeMale   = "MALE"   // 男
	GenderTypeFemale = "FEMALE" // 女
)

// 路线规划策略
const (
	DirectionPolicyDefault       = "DEFAULT"        // 默认
	DirectionPolicyShortDistance = "SHORT_DISTANCE" // 距离最短
	DirectionPolicyLeastDuration = "LEAST_DURATION" // 时长最少
)

// 管理员状态
const (
	AdminStatusNormal   = "NORMAL"   // 正常
	AdminStatusDisabled = "DISABLED" // 已禁用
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

// 用户账户日志类型
const (
	UserAccountLogTypeBalanceRecharge = "BALANCE_RECHARGE" // 余额充值
	UserAccountLogTypeOrderPayment    = "ORDER_PAYMENT"    // 支付订单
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

// 司机用工类型
const (
	DriverEmploymentTypeFullTime = "FULL_TIME" // 全职
	DriverEmploymentTypePartTime = "PART_TIME" // 兼职
)

// 司机用工签约状态
const (
	DriverEmploymentSignupStatusSigned   = "SIGNED"   // 已签约
	DriverEmploymentSignupStatusUnsigned = "UNSIGNED" // 未签约
	DriverEmploymentSignupStatusExpired  = "EXPIRED"  // 已过期
)

// 司机工作状态
const (
	DriverWorkStatusIdle               = "IDLE"                // 空闲
	DriverWorkStatusPendingAccept      = "PENDING_ACCEPT"      // 待接单
	DriverWorkStatusAccepted           = "ACCEPTED"            // 已接单
	DriverWorkStatusGoingOrigin        = "GOING_ORIGIN"        // 前往出发地
	DriverWorkStatusArrivedOrigin      = "ARRIVED_ORIGIN"      // 到达出发地
	DriverWorkStatusWaiting            = "WAITING"             // 等候中
	DriverWorkStatusDriving            = "DRIVING"             // 行驶中
	DriverWorkStatusArrivedDestination = "ARRIVED_DESTINATION" // 到达目的地
)

// 司机账户日志类型
const (
	DriverAccountLogTypeBalanceRecharge = "BALANCE_RECHARGE" // 余额充值
	DriverAccountLogTypeOrderCommission = "ORDER_COMMISSION" // 订单抽成
)

// 订单类型
const (
	OrderTypeMyself = "MYSELF" // 给自己叫
	OrderTypeFriend = "FRIEND" // 帮朋友叫
)

// 订单来源
const (
	OrderSourceUser    = "USER"    // 用户下单
	OrderSourceDriver  = "DRIVER"  // 司机下单
	OrderSourceAdmin   = "ADMIN"   // 后台下单
	OrderSourceChannel = "CHANNEL" // 渠道订单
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

// 订单计费状态
const (
	OrderBillingStatusNotStarted = "NOT_STARTED" // 未计费
	OrderBillingStatusInProgress = "IN_PROGRESS" // 计费中
	OrderBillingStatusFinished   = "FINISHED"    // 计费结束
)

// 费用编码
const (
	FeeCodeStartingFee = "STARTING_FEE" // 起步价
	FeeCodeMileageFee  = "MILEAGE_FEE"  // 里程费
	FeeCodeDurationFee = "DURATION_FEE" // 时长费
	FeeCodeWaitingFee  = "WAITING_FEE"  // 等候费
	FeeCodeOtherFee    = "OTHER_FEE"    // 其他费用
)

// 轨迹状态
const (
	TrackStatusIgnored       = 0 // 忽略
	TrackStatusProcessed     = 1 // 已处理
	TrackStatusFinished      = 2 // 已完成
	TrackStatusTimeNotSynced = 3 // 时间未同步
	TrackStatusNeedRecovery  = 4 // 需要恢复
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
