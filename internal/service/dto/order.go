package dto

import (
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
)

type (
	OrderAcceptByDriverIn struct {
		DriverID  string  // 司机编号
		OrderID   string  // 订单编号
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
	OrderAcceptByDriverOut struct{}
)

type (
	OrderArrivedDestinationByDriverIn struct {
		DriverID  string  // 司机编号
		OrderID   string  // 订单编号
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
	OrderArrivedDestinationByDriverOut struct{}
)

type (
	OrderArrivedOriginByDriverIn struct {
		DriverID  string  // 司机编号
		OrderID   string  // 订单编号
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
	OrderArrivedOriginByDriverOut struct{}
)

type (
	OrderBillingIn struct {
		OrderID string // 订单编号
	}
	OrderBillingOut struct{}
)

type (
	OrderBillingCalculateIn struct {
		OrderID        string      // 订单编号
		DrivingMileage float64     // 行驶里程；单位：米
		Now            *gtime.Time // 当前时间
	}
	OrderBillingCalculateOut struct {
		DrivingMileage  float64                // 行驶里程；单位：米
		DrivingDuration int                    // 行驶时长；单位：秒
		WaitingDuration int                    // 等候时长；单位：秒
		FeeDetails      []*OrderBillingFeeItem // 费用明细
		TotalAmount     float64                // 总金额；单位：元
		Version         int                    // 版本
	}
)

type (
	OrderBillingInfoIn struct {
		OrderID string // 订单编号
	}
	OrderBillingInfoOut struct {
		RuleDetails     []*OrderBillingRuleItem // 规则明细
		DirectionPolicy string                  // 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
		DrivingMileage  float64                 // 行驶里程；单位：米
		DrivingDuration int                     // 行驶时长；单位：秒
		WaitingDuration int                     // 等候时长；单位：秒
		FeeDetails      []*OrderBillingFeeItem  // 费用明细
		TotalAmount     float64                 // 总金额；单位：元
		Status          string                  // 状态；NOT_STARTED=未计费，IN_PROGRESS=计费中，FINISHED=计费结束
		Version         int                     // 版本
	}
	OrderBillingRuleItem struct {
		StartTime                      string  // 开始时间
		EndTime                        string  // 结束时间
		StartingPriceInRegion          float64 // 区域内起步价；单位：元
		StartingPriceInRegionMileage   float64 // 区域内起步价包含里程；单位：公里
		StartingPriceInRegionDuration  int     // 区域内起步价包含时长；单位：分钟
		StartingPriceOutRegion         float64 // 区域外起步价；单位：元
		StartingPriceOutRegionMileage  float64 // 区域外起步价包含里程；单位：公里
		StartingPriceOutRegionDuration int     // 区域外起步价包含时长；单位：分钟
		MileagePrice                   float64 // 里程费；单位：元/公里
		DurationPrice                  float64 // 时长费；单位：元/分钟
		FreeWaitingDuration            int     // 免费等候时长；单位：分钟
		WaitingPrice                   float64 // 等候费；单位：元/分钟
	}
	OrderBillingFeeItem struct {
		FeeCode     string  // 费用编码
		FeeName     string  // 费用名称
		FeeDescribe string  // 费用描述
		FeeAmount   float64 // 费用金额；单位：元
	}
)

type (
	OrderBillingInfoByAdminIn struct {
		OrderID string // 订单编号
	}
	OrderBillingInfoByAdminOut struct {
		DrivingMileage  float64                // 行驶里程；单位：公里
		DrivingDuration int                    // 行驶时长；单位：分钟
		WaitingDuration int                    // 等候时长；单位：分钟
		FeeDetails      []*OrderBillingFeeItem // 费用明细
		TotalAmount     float64                // 总金额；单位：元
		Status          string                 // 状态；NOT_STARTED=未计费，IN_PROGRESS=计费中，FINISHED=计费结束
	}
)

type (
	OrderBillingInfoByDriverIn struct {
		DriverID string // 司机编号
		OrderID  string // 订单编号
	}
	OrderBillingInfoByDriverOut struct {
		DrivingMileage  float64                // 行驶里程；单位：公里
		DrivingDuration int                    // 行驶时长；单位：分钟
		WaitingDuration int                    // 等候时长；单位：分钟
		FeeDetails      []*OrderBillingFeeItem // 费用明细
		TotalAmount     float64                // 总金额；单位：元
	}
)

type (
	OrderBillingInfoByUserIn struct {
		UserID  string // 用户编号
		OrderID string // 订单编号
	}
	OrderBillingInfoByUserOut struct {
		DrivingMileage  float64                // 行驶里程；单位：公里
		DrivingDuration int                    // 行驶时长；单位：分钟
		WaitingDuration int                    // 等候时长；单位：分钟
		FeeDetails      []*OrderBillingFeeItem // 费用明细
		TotalAmount     float64                // 总金额；单位：元
	}
)

type (
	OrderBillingScheduleIn  struct{}
	OrderBillingScheduleOut struct{}
)

type (
	OrderBillingScheduleInfoIn struct {
		OrderID string // 订单编号
	}
	OrderBillingScheduleInfoOut struct {
		NextAt  *gtime.Time // 下次时间
		Version int         // 版本
	}
)

type (
	OrderCancelByDriverIn struct {
		DriverID      string // 司机编号
		OrderID       string // 订单编号
		OrderIDSuffix string // 订单编号后四位
		CancelReason  string // 取消原因
	}
	OrderCancelByDriverOut struct {
		CancelCountLeft int // 剩余取消次数
	}
)

type (
	OrderCancelBySystemIn struct {
		OrderID      string // 订单编号
		CancelReason string // 取消原因
		Version      int    // 版本
	}
	OrderCancelBySystemOut struct{}
)

type (
	OrderCancelByUserIn struct {
		UserID       string // 用户编号
		OrderID      string // 订单编号
		CancelReason string // 取消原因
	}
	OrderCancelByUserOut struct {
		FeeDetails      []*OrderCancelFeeItem // 费用明细
		TotalAmount     float64               // 总金额；单位：元
		CancelCountLeft int                   // 剩余取消次数
	}
	OrderCancelFeeItem struct {
		FeeCode     string  // 费用编码
		FeeName     string  // 费用名称
		FeeDescribe string  // 费用描述
		FeeAmount   float64 // 费用金额；单位：元
	}
)

type (
	OrderCancelInfoByDriverIn struct {
		DriverID string // 司机编号
		OrderID  string // 订单编号
	}
	OrderCancelInfoByDriverOut struct {
		CancelCountLeft int // 剩余取消次数
	}
)

type (
	OrderCancelInfoByUserIn struct {
		UserID  string // 用户编号
		OrderID string // 订单编号
	}
	OrderCancelInfoByUserOut struct {
		FeeDetails      []*OrderCancelFeeItem // 费用明细
		TotalAmount     float64               // 总金额；单位：元
		CancelCountLeft int                   // 剩余取消次数
	}
)

type (
	OrderCheckCancelByDriverIn struct {
		Status string // 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
	}
	OrderCheckCancelByDriverOut struct{}
)

type (
	OrderCheckCancelByUserIn struct {
		Status string // 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
	}
	OrderCheckCancelByUserOut struct{}
)

type (
	OrderCommissionInfoIn struct {
		OrderID string // 订单编号
	}
	OrderCommissionInfoOut struct {
		CommissionRatio      float64 // 抽成比例；单位：百分比/单
		CommissionFee        float64 // 抽成费用；单位：元/单
		ExtraCommissionRatio float64 // 额外抽成比例；单位：百分比/单
		ExtraCommissionFee   float64 // 额外抽成费用；单位：元/单
		CommissionAmount     float64 // 抽成金额；单位：元
		Version              int     // 版本
	}
)

type (
	OrderCommissionInfoByAdminIn struct {
		OrderID string // 订单编号
	}
	OrderCommissionInfoByAdminOut struct {
		CommissionRatio      float64 // 抽成比例；单位：百分比/单
		CommissionFee        float64 // 抽成费用；单位：元/单
		ExtraCommissionRatio float64 // 额外抽成比例；单位：百分比/单
		ExtraCommissionFee   float64 // 额外抽成费用；单位：元/单
		CommissionAmount     float64 // 抽成金额；单位：元
	}
)

type (
	OrderConfirmFeeByDriverIn struct {
		DriverID       string  // 司机编号
		OrderID        string  // 订单编号
		FrontPhoto     string  // 车辆前面照片
		BackPhoto      string  // 车辆后面照片
		LeftPhoto      string  // 车辆左侧照片
		RightPhoto     string  // 车辆右侧照片
		PlatePhoto     string  // 车牌照片
		VinPhoto       string  // 车架号照片
		DashboardPhoto string  // 仪表照片
		InteriorPhoto  string  // 内饰照片
		TrunkPhoto     string  // 后备箱照片
		OtherFee       float64 // 其他费用；单位：元
		FeeDescribe    string  // 费用描述
		PaymentMethod  string  // 支付方式；ONLINE=线上支付，OFFLINE=线下支付
	}
	OrderConfirmFeeByDriverOut struct{}
)

type (
	OrderCreateByAdminIn struct {
		AdminID              string  // 管理员编号
		RegionID             string  // 区域编号
		ModeID               string  // 模式编号
		UserPhoneNumber      string  // 用户手机号码
		OriginAddress        string  // 出发地
		OriginLongitude      float64 // 出发地经度
		OriginLatitude       float64 // 出发地纬度
		DestinationAddress   string  // 目的地
		DestinationLongitude float64 // 目的地经度
		DestinationLatitude  float64 // 目的地纬度
		EstimateID           string  // 预估编号
		DispatchPolicy       string  // 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
	}
	OrderCreateByAdminOut struct {
		OrderID string // 订单编号
	}
)

type (
	OrderCreateByUserIn struct {
		UserID               string  // 用户编号
		OrderType            string  // 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
		PassengerPhoneNumber string  // 乘车人手机号码
		OriginAddress        string  // 出发地
		OriginLongitude      float64 // 出发地经度
		OriginLatitude       float64 // 出发地纬度
		DestinationAddress   string  // 目的地
		DestinationLongitude float64 // 目的地经度
		DestinationLatitude  float64 // 目的地纬度
		EstimateID           string  // 预估编号
		PaymentType          string  // 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
	}
	OrderCreateByUserOut struct {
		OrderID string // 订单编号
	}
)

type (
	OrderCreatePrepareByAdminIn struct {
		AdminID              string      // 管理员编号
		UserPhoneNumber      string      // 用户手机号码
		OriginAddress        string      // 出发地
		OriginLongitude      float64     // 出发地经度
		OriginLatitude       float64     // 出发地纬度
		DestinationAddress   string      // 目的地
		DestinationLongitude float64     // 目的地经度
		DestinationLatitude  float64     // 目的地纬度
		EstimateID           string      // 预估编号
		Now                  *gtime.Time // 当前时间
	}
	OrderCreatePrepareByAdminOut struct {
		UserID               string // 用户编号
		OrdererID            string // 下单人编号
		OrdererPhoneNumber   string // 下单人手机号码
		OrdererName          string // 下单人名称
		PassengerID          string // 乘车人编号
		PassengerPhoneNumber string // 乘车人手机号码
		PassengerName        string // 乘车人名称
	}
)

type (
	OrderCreatePrepareByUserIn struct {
		UserID               string      // 用户编号
		OrderType            string      // 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
		PassengerPhoneNumber string      // 乘车人手机号码
		OriginAddress        string      // 出发地
		OriginLongitude      float64     // 出发地经度
		OriginLatitude       float64     // 出发地纬度
		DestinationAddress   string      // 目的地
		DestinationLongitude float64     // 目的地经度
		DestinationLatitude  float64     // 目的地纬度
		EstimateID           string      // 预估编号
		PaymentType          string      // 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
		Now                  *gtime.Time // 当前时间
	}
	OrderCreatePrepareByUserOut struct {
		UserID               string // 用户编号
		OrdererID            string // 下单人编号
		OrdererPhoneNumber   string // 下单人手机号码
		OrdererName          string // 下单人名称
		PassengerID          string // 乘车人编号
		PassengerPhoneNumber string // 乘车人手机号码
		PassengerName        string // 乘车人名称
		PaymentType          string // 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
	}
)

type (
	OrderDispatchByGrabIn struct {
		OrderID string // 订单编号
		Version int    // 版本
	}
	OrderDispatchByGrabOut struct{}
)

type (
	OrderDispatchByMixedIn struct {
		OrderID string // 订单编号
		Version int    // 版本
	}
	OrderDispatchByMixedOut struct{}
)

type (
	OrderDispatchBySystemIn struct {
		OrderID string // 订单编号
		Version int    // 版本
	}
	OrderDispatchBySystemOut struct{}
)

type (
	OrderDispatchFailIn struct {
		OrderID string // 订单编号
		Version int    // 版本
	}
	OrderDispatchFailOut struct{}
)

type (
	OrderDispatchFinishIn struct {
		OrderID string // 订单编号
	}
	OrderDispatchFinishOut struct{}
)

type (
	OrderDispatchScheduleIn  struct{}
	OrderDispatchScheduleOut struct{}
)

type (
	OrderDispatchScheduleInfoIn struct {
		OrderID string // 订单编号
	}
	OrderDispatchScheduleInfoOut struct {
		DispatchPolicy string      // 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
		Round          int         // 轮次
		NextAt         *gtime.Time // 下次时间
		DeadlineAt     *gtime.Time // 截止时间
		Version        int         // 版本
	}
)

type (
	OrderDrivingByDriverIn struct {
		DriverID       string  // 司机编号
		OrderID        string  // 订单编号
		FrontPhoto     string  // 车辆前面照片
		BackPhoto      string  // 车辆后面照片
		LeftPhoto      string  // 车辆左侧照片
		RightPhoto     string  // 车辆右侧照片
		PlatePhoto     string  // 车牌照片
		VinPhoto       string  // 车架号照片
		DashboardPhoto string  // 仪表照片
		InteriorPhoto  string  // 内饰照片
		TrunkPhoto     string  // 后备箱照片
		Longitude      float64 // 经度
		Latitude       float64 // 纬度
	}
	OrderDrivingByDriverOut struct{}
)

type (
	OrderEstimateIn struct {
		OriginAddress        string  // 出发地
		OriginLongitude      float64 // 出发地经度
		OriginLatitude       float64 // 出发地纬度
		DestinationAddress   string  // 目的地
		DestinationLongitude float64 // 目的地经度
		DestinationLatitude  float64 // 目的地纬度
	}
	OrderEstimateOut struct {
		EstimateID       string               // 预估编号
		EstimateMileage  float64              // 预估里程；单位：公里
		EstimateDuration int                  // 预估时长；单位：分钟
		EstimateDetails  []*OrderEstimateItem // 预估明细
		EstimateAmount   float64              // 预估金额；单位：元
	}
	OrderEstimateItem struct {
		FeeCode     string  // 费用编码
		FeeName     string  // 费用名称
		FeeDescribe string  // 费用描述
		FeeAmount   float64 // 费用金额；单位：元
	}
)

type (
	OrderEstimateInfoIn struct {
		EstimateID string // 预估编号
	}
	OrderEstimateInfoOut struct {
		RegionID             string               // 区域编号
		OriginAddress        string               // 出发地
		OriginLongitude      float64              // 出发地经度
		OriginLatitude       float64              // 出发地纬度
		DestinationAddress   string               // 目的地
		DestinationLongitude float64              // 目的地经度
		DestinationLatitude  float64              // 目的地纬度
		ModeID               string               // 模式编号
		RuleDetails          []*OrderModeRuleItem // 规则明细
		DirectionPolicy      string               // 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
		EstimateMileage      float64              // 预估里程；单位：公里
		EstimateDuration     int                  // 预估时长：单位：分钟
		EstimateDetails      []*OrderEstimateItem // 预估明细
		EstimateAmount       float64              // 预估金额；单位：元
		CreatedAt            *gtime.Time          // 创建时间
		Version              int                  // 版本
	}
)

type (
	OrderEstimateInfoByAdminIn struct {
		EstimateID string // 预估编号
	}
	OrderEstimateInfoByAdminOut struct {
		EstimateMileage  float64              // 预估里程；单位：公里
		EstimateDuration int                  // 预估时长：单位：分钟
		EstimateDetails  []*OrderEstimateItem // 预估明细
		EstimateAmount   float64              // 预估金额；单位：元
	}
)

type (
	OrderGoingOriginByDriverIn struct {
		DriverID  string  // 司机编号
		OrderID   string  // 订单编号
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
	OrderGoingOriginByDriverOut struct{}
)

type (
	OrderInfoIn struct {
		OrderID string // 订单编号
	}
	OrderInfoOut struct {
		OrderType            string      // 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
		OrderSource          string      // 订单来源；USER=用户下单，DRIVER=司机下单，ADMIN=后台下单，CHANNEL=渠道订单
		RegionID             string      // 区域编号
		UserID               string      // 用户编号
		OrdererPhoneNumber   string      // 下单人手机号码
		OrdererName          string      // 下单人名称
		PassengerPhoneNumber string      // 乘车人手机号码
		PassengerName        string      // 乘车人名称
		OriginAddress        string      // 出发地
		OriginLongitude      float64     // 出发地经度
		OriginLatitude       float64     // 出发地纬度
		DestinationAddress   string      // 目的地
		DestinationLongitude float64     // 目的地经度
		DestinationLatitude  float64     // 目的地纬度
		EndAddress           string      // 结束地
		EndLongitude         float64     // 结束地经度
		EndLatitude          float64     // 结束地纬度
		EstimateID           string      // 预估编号
		ModeID               string      // 模式编号
		DispatchPolicy       string      // 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
		DriverID             string      // 司机编号
		DriverPhoneNumber    string      // 司机手机号码
		DriverName           string      // 司机名称
		PaymentType          string      // 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
		PaymentMethod        string      // 支付方式；ONLINE=线上支付，OFFLINE=下线支付
		PaymentAmount        float64     // 支付金额；单位：元
		OrderAmount          float64     // 订单金额；单位：元
		TotalAmount          float64     // 总金额；单位：元
		IsInRegion           bool        // 是否区域内下单
		IsEvaluate           bool        // 是否已评价
		IsInvoice            bool        // 是否已开票
		Status               string      // 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
		CancelType           string      // 取消类型；USER=用户取消，DRIVER=司机取消，ADMIN=管理员取消，SYSTEM=系统取消
		CancelReason         string      // 取消原因
		DispatchingAt        *gtime.Time // 派单时间
		AcceptedAt           *gtime.Time // 接单时间
		GoingOriginAt        *gtime.Time // 前往出发地时间
		ArrivedOriginAt      *gtime.Time // 到达出发地时间
		WaitingAt            *gtime.Time // 等候时间
		DrivingAt            *gtime.Time // 行驶时间
		ArrivedDestinationAt *gtime.Time // 到达目的地时间
		PaidAt               *gtime.Time // 支付时间
		CancelledAt          *gtime.Time // 取消时间
		CreatedAt            *gtime.Time // 创建时间
		Version              int         // 版本
	}
)

type (
	OrderInfoByAdminIn struct {
		OrderID string // 订单编号
	}
	OrderInfoByAdminOut struct {
		OrderType            string      // 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
		OrderSource          string      // 订单来源；USER=用户下单，DRIVER=司机下单，ADMIN=后台下单，CHANNEL=渠道订单
		RegionName           string      // 区域名称
		OrdererPhoneNumber   string      // 下单人手机号码
		OrdererName          string      // 下单人名称
		PassengerPhoneNumber string      // 乘车人手机号码
		PassengerName        string      // 乘车人名称
		OriginAddress        string      // 出发地
		OriginLongitude      float64     // 出发地经度
		OriginLatitude       float64     // 出发地纬度
		DestinationAddress   string      // 目的地
		DestinationLongitude float64     // 目的地经度
		DestinationLatitude  float64     // 目的地纬度
		EndAddress           string      // 结束地
		EndLongitude         float64     // 结束地经度
		EndLatitude          float64     // 结束地纬度
		EstimateID           string      // 预估编号
		ModeName             string      // 模式名称
		DispatchPolicy       string      // 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
		DriverPhoneNumber    string      // 司机手机号码
		DriverName           string      // 司机名称
		PaymentType          string      // 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
		PaymentMethod        string      // 支付方式；ONLINE=线上支付，OFFLINE=线下支付
		PaymentAmount        float64     // 支付金额；单位：元
		OrderAmount          float64     // 订单金额；单位：元
		TotalAmount          float64     // 总金额；单位：元
		IsEvaluate           bool        // 是否已评价
		IsInvoice            bool        // 是否已开票
		Status               string      // 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
		CancelType           string      // 取消类型；USER=用户取消，DRIVER=司机取消，ADMIN=后台取消，SYSTEM=系统取消
		CancelReason         string      // 取消原因
		DispatchingAt        *gtime.Time // 派单时间
		AcceptedAt           *gtime.Time // 接单时间
		GoingOriginAt        *gtime.Time // 前往出发地时间
		ArrivedOriginAt      *gtime.Time // 到达出发地时间
		WaitingAt            *gtime.Time // 等候时间
		DrivingAt            *gtime.Time // 行驶时间
		ArrivedDestinationAt *gtime.Time // 到达目的地时间
		PaidAt               *gtime.Time // 支付时间
		CancelledAt          *gtime.Time // 取消时间
		CreatedAt            *gtime.Time // 创建时间
	}
)

type (
	OrderInfoByDriverIn struct {
		DriverID string // 司机编号
		OrderID  string // 订单编号
	}
	OrderInfoByDriverOut struct {
		UserID               string      // 用户编号
		UserPhoneNumber      string      // 用户手机号码
		UserName             string      // 用户名称
		OriginAddress        string      // 出发地
		OriginLongitude      float64     // 出发地经度
		OriginLatitude       float64     // 出发地纬度
		DestinationAddress   string      // 目的地
		DestinationLongitude float64     // 目的地经度
		DestinationLatitude  float64     // 目的地纬度
		EndAddress           string      // 结束地
		EndLongitude         float64     // 结束地经度
		EndLatitude          float64     // 结束地纬度
		ModeID               string      // 模式编号
		PaymentMethod        string      // 支付方式；ONLINE=线上支付，OFFLINE=线下支付
		PaymentAmount        float64     // 支付金额；单位：元
		OrderAmount          float64     // 订单金额；单位：元
		TotalAmount          float64     // 总金额；单位：元
		Status               string      // 状态；ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
		CancelType           string      // 取消类型；USER=用户取消，DRIVER=司机取消，ADMIN=后台取消，SYSTEM=系统取消
		CancelReason         string      // 取消原因
		PaidAt               *gtime.Time // 支付时间
		CancelledAt          *gtime.Time // 取消时间
		CreatedAt            *gtime.Time // 创建时间
		Version              int         // 版本
	}
)

type (
	OrderInfoByUserIn struct {
		UserID  string // 用户编号
		OrderID string // 订单编号
	}
	OrderInfoByUserOut struct {
		OriginAddress        string      // 出发地
		OriginLongitude      float64     // 出发地经度
		OriginLatitude       float64     // 出发地纬度
		DestinationAddress   string      // 目的地
		DestinationLongitude float64     // 目的地经度
		DestinationLatitude  float64     // 目的地纬度
		EndAddress           string      // 结束地
		EndLongitude         float64     // 结束地经度
		EndLatitude          float64     // 结束地纬度
		DriverID             string      // 司机编号
		DriverName           string      // 司机名称
		PaymentMethod        string      // 支付方式；ONLINE=线上支付，OFFLINE=线下支付
		PaymentAmount        float64     // 支付金额；单位：元
		OrderAmount          float64     // 订单金额；单位：元
		TotalAmount          float64     // 总金额；单位：元
		IsEvaluate           bool        // 是否已评价
		IsInvoice            bool        // 是否已开票
		Status               string      // 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
		PaidAt               *gtime.Time // 支付时间
		CancelledAt          *gtime.Time // 取消时间
		CreatedAt            *gtime.Time // 创建时间
		Version              int         // 版本
	}
)

type (
	OrderListByAdminIn struct {
		StartAt     *gtime.Time // 开始时间
		EndAt       *gtime.Time // 结束时间
		Keyword     string      // 订单编号/名称/手机号码
		OrderType   string      // 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
		OrderSource string      // 订单来源；USER=用户下单，DRIVER=司机下单，ADMIN=后台下单，CHANNEL=渠道订单
		RegionID    string      // 区域编号
		Status      string      // 状态；DISPATCHING=派单中，ONGOING=进行中，UNPAID=未支付，COMPLETED=已完成，CANCELLED=已取消
		PageNo      int         // 页码
		PageSize    int         // 每页条数
	}
	OrderListByAdminOut struct {
		List       []*OrderItemByAdmin // 列表
		TotalCount int                 // 总数
	}
	OrderItemByAdmin struct {
		OrderID            string      // 订单编号
		OrderType          string      // 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
		OrderSource        string      // 订单来源；USER=用户下单，DRIVER=司机下单，ADMIN=后台下单，CHANNEL=渠道订单
		RegionName         string      // 区域名称
		UserPhoneNumber    string      // 用户手机号码
		UserName           string      // 用户名称
		OriginAddress      string      // 出发地
		DestinationAddress string      // 目的地
		DriverPhoneNumber  string      // 司机手机号码
		DriverName         string      // 司机名称
		TotalAmount        float64     // 总金额；单位：元
		Status             string      // 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
		CreatedAt          *gtime.Time // 创建时间
	}
)

type (
	OrderListByDriverIn struct {
		DriverID string      // 司机编号
		StartAt  *gtime.Time // 开始时间
		EndAt    *gtime.Time // 结束时间
		Status   string      // 状态；ONGOING=进行中，UNPAID=未支付，COMPLETED=已完成，CANCELLED=已取消
		PageNo   int         // 页码
		PageSize int         // 每页条数
	}
	OrderListByDriverOut struct {
		List       []*OrderItemByDriver // 列表
		TotalCount int                  // 总数
	}
	OrderItemByDriver struct {
		OrderID            string      // 订单编号
		OriginAddress      string      // 出发地
		DestinationAddress string      // 目的地
		TotalAmount        float64     // 总金额；单位：元
		Status             string      // 状态；ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
		CreatedAt          *gtime.Time // 创建时间
	}
)

type (
	OrderListByUserIn struct {
		UserID   string      // 用户编号
		StartAt  *gtime.Time // 开始时间
		EndAt    *gtime.Time // 结束时间
		Status   string      // 状态；ONGOING=进行中，COMPLETED=已完成，CANCELLED=已取消
		PageNo   int         // 页码
		PageSize int         // 每页条数
	}
	OrderListByUserOut struct {
		List       []*OrderItemByUser // 列表
		TotalCount int                // 总数
	}
	OrderItemByUser struct {
		OrderID            string      // 订单编号
		OriginAddress      string      // 出发地
		DestinationAddress string      // 目的地
		TotalAmount        float64     // 总金额；单位：元
		Status             string      // 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
		CreatedAt          *gtime.Time // 创建时间
	}
)

type (
	OrderLogListIn struct {
		OrderID  string // 订单编号
		PageNo   int    // 页码
		PageSize int    // 每页条数
	}
	OrderLogListOut struct {
		List       []*OrderLogItem // 列表
		TotalCount int             // 总数
	}
	OrderLogItem struct {
		OperatorID   string      // 操作人编号
		OperatorType string      // 操作人类型；USER=用户，DRIVER=司机，ADMIN=管理员，SYSTEM=系统
		OperatorName string      // 操作人名称
		Content      string      // 内容
		Longitude    float64     // 经度
		Latitude     float64     // 纬度
		CreatedAt    *gtime.Time // 创建时间
	}
)

type (
	OrderModeDetailsIn struct {
		ModeID   string // 模式编号
		RegionID string // 区域编号
		Time     string // 时间
	}
	OrderModeDetailsOut struct {
		RuleItem        *OrderModeRuleItem   // 规则项
		RuleDetails     []*OrderModeRuleItem // 规则明细
		DirectionPolicy string               // 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
		DispatchPolicy  string               // 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
	}
)

type (
	OrderModeInfoIn struct {
		ModeID string // 模式编号
	}
	OrderModeInfoOut struct {
		RegionID               string                      // 区域编号
		ModeName               string                      // 模式名称
		RuleDetails            []*OrderModeRuleItem        // 规则明细
		ExtraCommissions       []*OrderModeExtraCommission // 额外抽成
		DirectionPolicy        string                      // 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
		DispatchPolicy         string                      // 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
		IsUploadAroundPhoto    bool                        // 是否上传车辆四周照片
		IsUploadPlatePhoto     bool                        // 是否上传车牌照片
		IsUploadVinPhoto       bool                        // 是否上传车架号照片
		IsUploadDashboardPhoto bool                        // 是否上传仪表照片
		IsUploadInteriorPhoto  bool                        // 是否上传内饰照片
		IsUploadTrunkPhoto     bool                        // 是否上传后备箱照片
		IsDefault              bool                        // 是否默认
		Status                 bool                        // 状态；true=启用，false=禁用
		Version                int                         // 版本
	}
	OrderModeRuleItem struct {
		StartTime                      string  // 开始时间
		EndTime                        string  // 结束时间
		StartingPriceInRegion          float64 // 区域内起步价；单位：元
		StartingPriceInRegionMileage   float64 // 区域内起步价包含里程；单位：公里
		StartingPriceInRegionDuration  int     // 区域内起步价包含时长；单位：分钟
		StartingPriceOutRegion         float64 // 区域外起步价；单位：元
		StartingPriceOutRegionMileage  float64 // 区域外起步价包含里程；单位：公里
		StartingPriceOutRegionDuration int     // 区域外起步价包含时长；单位：分钟
		MileagePrice                   float64 // 里程费；单位：元/公里
		DurationPrice                  float64 // 时长费；单位：元/分钟
		FreeWaitingDuration            int     // 免费等候时长；单位：分钟
		WaitingPrice                   float64 // 等候费；单位：元/分钟
	}
	OrderModeExtraCommission struct {
		EmploymentType  string  // 用工类型；FULL_TIME=全职，PART_TIME=兼职
		CommissionRatio float64 // 抽成比例；单位：百分比/单
		CommissionFee   float64 // 抽成费用；单位：元/单
	}
)

type (
	OrderModeOptionIn struct {
		RegionID string // 区域编号
	}
	OrderModeOptionOut struct {
		Option []*OrderModeOptionItem // 选项
	}
	OrderModeOptionItem struct {
		ModeID   string // 模式编号
		ModeName string // 模式名称
	}
)

type (
	OrderModeRuleItemIn struct {
		RuleDetails any    // 规则明细
		Time        string // 时间
	}
	OrderModeRuleItemOut struct {
		RuleItem *OrderModeRuleItem // 规则项
	}
)

type (
	OrderPendingAcceptListByDriverIn struct {
		DriverID string // 司机编号
	}
	OrderPendingAcceptListByDriverOut struct {
		List []*OrderPendingAcceptItem // 列表
	}
	OrderPendingAcceptItem struct {
		OrderID            string // 订单编号
		OriginAddress      string // 出发地
		DestinationAddress string // 目的地
		IsGrab             bool   // 是否抢单
	}
)

type (
	OrderPendingAcceptNoticeByDriverIn struct {
		DriverID string // 司机编号
	}
	OrderPendingAcceptNoticeByDriverOut struct{}
)

type (
	OrderPhotoInfoIn struct {
		OrderID string // 订单编号
	}
	OrderPhotoInfoOut struct {
		Before *OrderPhotoInfo // 服务前
		After  *OrderPhotoInfo // 服务后
	}
	OrderPhotoInfo struct {
		FrontPhoto     string // 车辆前面照片
		BackPhoto      string // 车辆后面照片
		LeftPhoto      string // 车辆左面照片
		RightPhoto     string // 车辆右面照片
		PlatePhoto     string // 车牌照片
		VinPhoto       string // 车架号照片
		DashboardPhoto string // 仪表照片
		InteriorPhoto  string // 内饰照片
		TrunkPhoto     string // 后备箱照片
	}
)

type (
	OrderPhotoInfoByAdminIn struct {
		OrderID string // 订单编号
	}
	OrderPhotoInfoByAdminOut struct {
		Before *OrderPhotoInfo // 服务前
		After  *OrderPhotoInfo // 服务后
	}
)

type (
	OrderPhotoInfoByDriverIn struct {
		DriverID string // 司机编号
		OrderID  string // 订单编号
	}
	OrderPhotoInfoByDriverOut struct {
		Before *OrderPhotoInfo // 服务前
		After  *OrderPhotoInfo // 服务后
	}
)

type (
	OrderPhotoInfoByUserIn struct {
		UserID  string // 用户编号
		OrderID string // 订单编号
	}
	OrderPhotoInfoByUserOut struct {
		Before *OrderPhotoInfo // 服务前
		After  *OrderPhotoInfo // 服务后
	}
)

type (
	OrderRealtimeInfoByDriverIn struct {
		DriverID string // 司机编号
		OrderID  string // 订单编号
	}
	OrderRealtimeInfoByDriverOut struct {
		OriginAddress          string  // 出发地
		OriginLongitude        float64 // 出发地经度
		OriginLatitude         float64 // 出发地纬度
		DestinationAddress     string  // 目的地
		DestinationLongitude   float64 // 目的地经度
		DestinationLatitude    float64 // 目的地纬度
		ModeName               string  // 模式名称
		DirectionPolicy        string  // 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
		IsUploadAroundPhoto    bool    // 是否上传车辆四周照片
		IsUploadPlatePhoto     bool    // 是否上传车牌照片
		IsUploadVinPhoto       bool    // 是否上传车架号照片
		IsUploadDashboardPhoto bool    // 是否上传仪表照片
		IsUploadInteriorPhoto  bool    // 是否上传内饰照片
		IsUploadTrunkPhoto     bool    // 是否上传后备箱照片
		TotalAmount            float64 // 总金额；单位：元
		Status                 string  // 状态；ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
	}
)

type (
	OrderRealtimeInfoByUserIn struct {
		UserID  string // 用户编号
		OrderID string // 订单编号
	}
	OrderRealtimeInfoByUserOut struct {
		OriginAddress        string               // 出发地
		OriginLongitude      float64              // 出发地经度
		OriginLatitude       float64              // 出发地纬度
		DestinationAddress   string               // 目的地
		DestinationLongitude float64              // 目的地经度
		DestinationLatitude  float64              // 目的地纬度
		TotalAmount          float64              // 总金额；单位：元
		Status               string               // 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
		DriverInfo           *OrderDriverInfo     // 司机信息
		DriverLocation       *OrderDriverLocation // 司机定位
	}
	OrderDriverInfo struct {
		DriverID     string  // 司机编号
		PhoneNumber  string  // 手机号码
		Name         string  // 名称
		Rate         float64 // 评分
		ServiceCount int     // 服务次数
	}
	OrderDriverLocation struct {
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
)

type (
	OrderRecordingListByAdminIn struct {
		OrderID      string // 订单编号
		UploaderType string // 上传人类型；USER=用户，DRIVER=司机
		PageNo       int    // 页码
		PageSize     int    // 每页条数
	}
	OrderRecordingListByAdminOut struct {
		List       []*OrderRecordingItem // 列表
		TotalCount int                   // 总数
	}
	OrderRecordingItem struct {
		RecordingFile     string      // 录音文件
		RecordingDuration int         // 录音时长；单位：秒
		CreatedAt         *gtime.Time // 创建时间
	}
)

type (
	OrderRecordingUploadByDriverIn struct {
		DriverID          string            // 司机编号
		OrderID           string            // 订单编号
		RecordingFile     *ghttp.UploadFile // 录音文件
		RecordingDuration int               // 录音时长；单位：秒
	}
	OrderRecordingUploadByDriverOut struct{}
)

type (
	OrderRecordingUploadByUserIn struct {
		UserID            string            // 用户编号
		OrderID           string            // 订单编号
		RecordingFile     *ghttp.UploadFile // 录音文件
		RecordingDuration int               // 录音时长；单位：秒
	}
	OrderRecordingUploadByUserOut struct{}
)

type (
	OrderTrackIn struct {
		OrderID   string  // 订单编号
		DriverID  string  // 司机编号
		Longitude float64 // 经度
		Latitude  float64 // 纬度
		Timestamp int64   // 时间戳；单位：毫秒
	}
	OrderTrackOut struct{}
)

type (
	OrderTrackArchiveIn  struct{}
	OrderTrackArchiveOut struct{}
)

type (
	OrderTrackFinishIn struct {
		OrderID   string  // 订单编号
		DriverID  string  // 司机编号
		Longitude float64 // 经度
		Latitude  float64 // 纬度
		Timestamp int64   // 时间戳；单位：毫秒
	}
	OrderTrackFinishOut struct {
		DrivingMileage float64 // 行驶里程；单位：米
		Longitude      float64 // 经度
		Latitude       float64 // 纬度
		Timestamp      int64   // 时间戳；单位：毫秒
	}
)

type (
	OrderTrackListIn struct {
		OrderID  string // 订单编号
		PageNo   int    // 页码
		PageSize int    // 每页条数
	}
	OrderTrackListOut struct {
		List       []*OrderTrackItem // 列表
		TotalCount int               // 总数
	}
	OrderTrackItem struct {
		Longitude float64 // 经度
		Latitude  float64 // 纬度
		Distance  float64 // 距离；单位：米
		Timestamp int64   // 时间戳；单位：毫秒
	}
)

type (
	OrderTrackMileageIn struct {
		OrderID   string      // 订单编号
		DrivingAt *gtime.Time // 行驶时间
		Now       *gtime.Time // 当前时间
	}
	OrderTrackMileageOut struct {
		DrivingMileage float64 // 行驶里程；单位：米
	}
)

type (
	OrderTrackRecoveryIn struct {
		OrderID    string      // 订单编号
		DriverID   string      // 司机编号
		RecoveryAt *gtime.Time // 恢复时间
	}
	OrderTrackRecoveryOut struct {
		Status bool // 状态
	}
)

type (
	OrderTrackSyncIn struct {
		OrderID string // 订单编号
	}
	OrderTrackSyncOut struct {
		Status bool // 状态
	}
	OrderTrackSyncPoint struct {
		DrivingMileage float64 // 行驶里程；单位：米
		Longitude      float64 // 经度
		Latitude       float64 // 纬度
		Distance       float64 // 距离；单位：米
		Timestamp      int64   // 时间戳；单位：毫秒
	}
)

type (
	OrderWaitingByDriverIn struct {
		DriverID  string  // 司机编号
		OrderID   string  // 订单编号
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
	OrderWaitingByDriverOut struct{}
)
