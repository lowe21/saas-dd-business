package dto

import (
	"time"

	"github.com/gogf/gf/v2/os/gtime"
)

type (
	AdminCheckConfigIn struct {
		RegionID          string                         // 区域编号
		Region            *AdminConfigRegion             // 区域
		DriverEmployments []*AdminConfigDriverEmployment // 司机用工
		OrderMode         *AdminConfigOrderMode          // 订单模式
	}
	AdminCheckConfigOut struct{}
)

type (
	AdminCheckLoginIPIn struct {
		LoginIP string // 登录IP地址
		LastIP  string // 上次IP地址
	}
	AdminCheckLoginIPOut struct{}
)

type (
	AdminCheckLoginLockIn struct {
		AdminID string      // 管理员编号
		Now     *gtime.Time // 当前时间
	}
	AdminCheckLoginLockOut struct {
		FailedCount int         // 失败次数
		LockedAt    *gtime.Time // 锁定时间
		Version     int         // 版本
	}
)

type (
	AdminCheckLoginPhoneNumberIn struct {
		PhoneNumber string // 手机号码
	}
	AdminCheckLoginPhoneNumberOut struct {
		AdminID  string // 管理员编号
		Password string // 密码
		IP       string // IP地址
	}
)

type (
	AdminCheckLoginPasswordIn struct {
		AdminID        string // 管理员编号
		Password       string // 密码
		HashedPassword string // 哈希密码
	}
	AdminCheckLoginPasswordOut struct{}
)

type (
	AdminCheckLoginSMSCodeIn struct {
		AdminID string // 管理员编号
		SMSCode string // 短信验证码
	}
	AdminCheckLoginSMSCodeOut struct{}
)

type (
	AdminConfigAddIn struct {
		Region            *AdminConfigRegion             // 区域
		DriverEmployments []*AdminConfigDriverEmployment // 司机用工
		OrderMode         *AdminConfigOrderMode          // 订单模式
	}
	AdminConfigAddOut struct {
		RegionID string // 区域编号
	}
	AdminConfigRegion struct {
		RegionCode  string                  // 区域编码
		RegionName  string                  // 区域名称
		RegionFence *AdminConfigRegionFence // 区域围栏
		Status      bool                    // 状态；true=启用，false=禁用
		Sort        int                     // 排序
	}
	AdminConfigRegionFence struct {
		Type        string        `json:"type"`        // 几何类型
		Coordinates [][][]float64 `json:"coordinates"` // 坐标
	}
	AdminConfigDriverEmployment struct {
		EmploymentType  string  // 用工类型；FULL_TIME=全职，PART_TIME=兼职
		MonthlyFee      float64 // 包月费用；单位：元/月
		CommissionRatio float64 // 抽成比例；单位：百分比/单
		CommissionFee   float64 // 抽成费用；单位：元/单
		Status          bool    // 状态；true=启用，false=禁用
	}
	AdminConfigOrderMode struct {
		ModeName               string                                 // 模式名称
		RuleDetails            []*AdminConfigOrderModeRuleItem        // 规则明细
		ExtraCommissions       []*AdminConfigOrderModeExtraCommission // 额外抽成
		DirectionPolicy        string                                 // 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
		DispatchPolicy         string                                 // 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
		IsUploadAroundPhoto    bool                                   // 是否上传车辆四周照片
		IsUploadPlatePhoto     bool                                   // 是否上传车牌照片
		IsUploadVinPhoto       bool                                   // 是否上传车架号照片
		IsUploadDashboardPhoto bool                                   // 是否上传仪表照片
		IsUploadInteriorPhoto  bool                                   // 是否上传内饰照片
		IsUploadTrunkPhoto     bool                                   // 是否上传后备箱照片
		Status                 bool                                   // 状态；true=启用，false=禁用
	}
	AdminConfigOrderModeRuleItem struct {
		StartTime                      string  // 开始时间；格式：HH:mm
		EndTime                        string  // 结束时间；格式：HH:mm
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
	AdminConfigOrderModeExtraCommission struct {
		EmploymentType  string  // 用工类型；FULL_TIME=全职，PART_TIME=兼职
		CommissionRatio float64 // 抽成比例；单位：百分比/单
		CommissionFee   float64 // 抽成费用；单位：元/单
	}
)

type (
	AdminConfigEditIn struct {
		RegionID          string                         // 区域编号
		Region            *AdminConfigRegion             // 区域
		DriverEmployments []*AdminConfigDriverEmployment // 司机用工
		OrderMode         *AdminConfigOrderMode          // 订单模式
	}
	AdminConfigEditOut struct{}
)

type (
	AdminConfigInfoIn struct {
		RegionID string // 区域编号
	}
	AdminConfigInfoOut struct {
		Region            *AdminConfigRegion             // 区域
		DriverEmployments []*AdminConfigDriverEmployment // 司机用工
		OrderMode         *AdminConfigOrderMode          // 订单模式

	}
)

type (
	AdminConfigListIn struct {
		PageNo   int // 页码
		PageSize int // 每页条数
	}
	AdminConfigListOut struct {
		List       []*AdminConfigItem // 列表
		TotalCount int                // 总数
	}
	AdminConfigItem struct {
		RegionID   string      // 区域编号
		RegionName string      // 区域名称
		Status     bool        // 状态；true=启用，false=禁用
		Sort       int         // 排序
		CreatedAt  *gtime.Time // 创建时间
	}
)

type (
	AdminInfoIn struct {
		AdminID string // 管理员编号
	}
	AdminInfoOut struct {
		PhoneNumber   string // 手机号码
		Name          string // 名称
		Password      string // 密码
		IP            string // IP地址
		TokenID       string // 令牌编号
		SessionKey    string // 会话密钥
		IsRoot        bool   // 是否为超级管理员
		Status        string // 状态；NORMAL=正常，DISABLED=已禁用
		DisableReason string // 禁用原因
		Version       int    // 版本
	}
)

type (
	AdminInfoByPhoneNumberIn struct {
		PhoneNumber string // 手机号码
	}
	AdminInfoByPhoneNumberOut struct {
		AdminID       string // 管理员编号
		Name          string // 名称
		Password      string // 密码
		IP            string // IP地址
		TokenID       string // 令牌编号
		SessionKey    string // 会话密钥
		IsRoot        bool   // 是否为超级管理员
		Status        string // 状态；NORMAL=正常，DISABLED=已禁用
		DisableReason string // 禁用原因
		Version       int    // 版本
	}
)

type (
	AdminPasswordLoginIn struct {
		PhoneNumber string // 手机号码
		Password    string // 密码
	}
	AdminPasswordLoginOut struct {
		Token      string    // 令牌
		Expires    time.Time // 到期时间
		SessionKey string    // 会话密钥
	}
)

type (
	AdminSMSCodeIn struct {
		PhoneNumber string // 手机号码
	}
	AdminSMSCodeOut struct {
		Interval int // 间隔时间；单位：秒
	}
)

type (
	AdminSMSInfoIn struct {
		AdminID string // 管理员编号
	}
	AdminSMSInfoOut struct {
		SMSCode   string      // 短信验证码
		SentAt    *gtime.Time // 发送时间
		ExpiredAt *gtime.Time // 到期时间
		Version   int         // 版本
	}
)

type (
	AdminSMSLoginIn struct {
		PhoneNumber string // 手机号码
		SMSCode     string // 短信验证码
	}
	AdminSMSLoginOut struct {
		Token      string    // 令牌
		Expires    time.Time // 到期时间
		SessionKey string    // 会话密钥
	}
)
