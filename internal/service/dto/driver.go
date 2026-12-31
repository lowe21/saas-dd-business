package dto

import (
	"time"

	"github.com/gogf/gf/v2/os/gtime"
)

type (
	DriverAccountInfoIn struct {
		DriverID string // 司机编号
	}
	DriverAccountInfoOut struct {
		Balance           float64 // 余额；单位：元
		WithdrawingAmount float64 // 提现中金额；单位：元
		WithdrawnAmount   float64 // 已提现金额；单位：元
		TotalOrderCount   int     // 总订单数
		TotalIncomeAmount float64 // 总收入金额；单位：元
		Version           int     // 版本
	}
)

type (
	DriverAccountInfoByAdminIn struct {
		DriverID string // 司机编号
	}
	DriverAccountInfoByAdminOut struct {
		Balance           float64 // 余额；单位：元
		WithdrawingAmount float64 // 提现中金额；单位：元
		WithdrawnAmount   float64 // 已提现金额；单位：元
		TotalOrderCount   int     // 总订单数
		TotalIncomeAmount float64 // 总收入金额；单位：元
	}
)

type (
	DriverAccountLogListIn struct {
		DriverID string // 司机编号
		PageNo   int    // 页码
		PageSize int    // 每页条数
	}
	DriverAccountLogListOut struct {
		List       []*DriverAccountLogItem // 列表
		TotalCount int                     // 总数
	}
	DriverAccountLogItem struct {
		OperatorID   string      // 操作人编号
		OperatorType string      // 操作人类型；DRIVER=司机，ADMIN=管理员，SYSTEM=系统
		OperatorName string      // 操作人名称
		Type         string      // 类型；BALANCE_RECHARGE=余额充值，ORDER_COMMISSION=订单抽成
		Amount       float64     // 金额；单位：元
		Describe     string      // 描述
		RelatedID    string      // 关联编号
		CreatedAt    *gtime.Time // 创建时间
	}
)

type (
	DriverApplicationDetailsIn struct {
		DriverID string // 司机编号
	}
	DriverApplicationDetailsOut struct {
		Info    *DriverApplicationInfo      // 申请信息
		LogList []*DriverApplicationLogItem // 日志列表
	}
	DriverApplicationInfo struct {
		ApplicationID            string      // 申请编号
		RegionID                 string      // 区域编号
		Name                     string      // 名称
		Gender                   string      // 性别；MALE=男，FEMALE=女
		Address                  string      // 住址
		IDCardNumber             string      // 身份证号码
		IDCardStartDate          *gtime.Time // 身份证有效期起始日期
		IDCardEndDate            *gtime.Time // 身份证有效期结束日期
		IDCardIsLongterm         bool        // 身份证是否长期
		IDCardPortrait           string      // 身份证人像面照片
		IDCardNational           string      // 身份证国徽面照片
		IDCardHandheld           string      // 身份证手持照片
		DriverLicenseType        string      // 驾驶证类型
		DriverLicenseIssueDate   *gtime.Time // 驾驶证领取日期
		DriverLicenseExpiryDate  *gtime.Time // 驾驶证到期日期
		DriverLicenseIsLongterm  bool        // 驾驶证是否长期
		DriverLicenseOriginal    string      // 驾驶证正本照片
		DriverLicenseCopy        string      // 驾驶证副本照片
		NoCriminalLetter         string      // 无犯罪记录证明照片
		UrgentContactPhoneNumber string      // 紧急联系人手机号码
		UrgentContactName        string      // 紧急联系人名称
		Status                   string      // 状态；REVIEWING=审核中，APPROVED=已通过，REJECTED=已驳回
		RejectReason             string      // 驳回原因
		CreatedAt                *gtime.Time // 创建时间
	}
)

type (
	DriverApplicationInfoIn struct {
		ApplicationID string // 申请编号
	}
	DriverApplicationInfoOut struct {
		DriverID                 string      // 司机编号
		RegionID                 string      // 区域编号
		Name                     string      // 名称
		Gender                   string      // 性别；MALE=男，FEMALE=女
		Address                  string      // 住址
		IDCardNumber             string      // 身份证号码
		IDCardStartDate          *gtime.Time // 身份证有效期起始日期
		IDCardEndDate            *gtime.Time // 身份证有效期结束日期
		IDCardIsLongterm         bool        // 身份证是否长期
		IDCardPortrait           string      // 身份证人像面照片
		IDCardNational           string      // 身份证国徽面照片
		IDCardHandheld           string      // 身份证手持照片
		DriverLicenseType        string      // 驾驶证类型
		DriverLicenseIssueDate   *gtime.Time // 驾驶证领取日期
		DriverLicenseExpiryDate  *gtime.Time // 驾驶证到期日期
		DriverLicenseIsLongterm  bool        // 驾驶证是否长期
		DriverLicenseOriginal    string      // 驾驶证正本照片
		DriverLicenseCopy        string      // 驾驶证副本照片
		NoCriminalLetter         string      // 无犯罪记录证明照片
		UrgentContactPhoneNumber string      // 紧急联系人手机号码
		UrgentContactName        string      // 紧急联系人名称
		Status                   string      // 状态；REVIEWING=审核中，APPROVED=已通过，REJECTED=已驳回
		RejectReason             string      // 驳回原因
		ReviewerID               string      // 审核人编号
		ReviewerName             string      // 审核人名称
		ReviewedAt               *gtime.Time // 审核时间
		CreatedAt                *gtime.Time // 创建时间
		Version                  int         // 版本
	}
)

type (
	DriverApplicationInfoByAdminIn struct {
		ApplicationID string // 申请编号
	}
	DriverApplicationInfoByAdminOut struct {
		RegionName               string      // 区域名称
		Name                     string      // 名称
		Gender                   string      // 性别；MALE=男，FEMALE=女
		Address                  string      // 住址
		IDCardNumber             string      // 身份证号码
		IDCardStartDate          *gtime.Time // 身份证有效期起始日期
		IDCardEndDate            *gtime.Time // 身份证有效期结束日期
		IDCardIsLongterm         bool        // 身份证是否长期
		IDCardPortrait           string      // 身份证人像面照片
		IDCardNational           string      // 身份证国徽面照片
		IDCardHandheld           string      // 身份证手持照片
		DriverLicenseType        string      // 驾驶证类型
		DriverLicenseIssueDate   *gtime.Time // 驾驶证领取日期
		DriverLicenseExpiryDate  *gtime.Time // 驾驶证到期日期
		DriverLicenseIsLongterm  bool        // 驾驶证是否长期
		DriverLicenseOriginal    string      // 驾驶证正本照片
		DriverLicenseCopy        string      // 驾驶证副本照片
		NoCriminalLetter         string      // 无犯罪记录证明照片
		UrgentContactPhoneNumber string      // 紧急联系人手机号码
		UrgentContactName        string      // 紧急联系人名称
		Status                   string      // 状态；REVIEWING=审核中，APPROVED=已通过，REJECTED=已驳回
		RejectReason             string      // 驳回原因
		ReviewerName             string      // 审核人名称
		ReviewedAt               *gtime.Time // 审核时间
		CreatedAt                *gtime.Time // 创建时间
	}
)

type (
	DriverApplicationListByAdminIn struct {
		StartAt  *gtime.Time // 开始时间
		EndAt    *gtime.Time // 结束时间
		Keyword  string      // 申请编号/名称
		RegionID string      // 区域编号
		Status   string      // 状态；REVIEWING=审核中，APPROVED=已通过，REJECTED=已驳回
		PageNo   int         // 页码
		PageSize int         // 每页条数
	}
	DriverApplicationListByAdminOut struct {
		List       []*DriverApplicationItemByAdmin // 列表
		TotalCount int                             // 总数
	}
	DriverApplicationItemByAdmin struct {
		ApplicationID string      // 申请编号
		RegionName    string      // 区域名称
		Name          string      // 名称
		Gender        string      // 性别；MALE=男，FEMALE=女
		Status        string      // 状态；REVIEWING=审核中，APPROVED=已通过，REJECTED=已驳回
		RejectReason  string      // 驳回原因
		CreatedAt     *gtime.Time // 创建时间
	}
)

type (
	DriverApplicationLogListIn struct {
		ApplicationID string // 申请编号
	}
	DriverApplicationLogListOut struct {
		List []*DriverApplicationLogItem // 列表
	}
	DriverApplicationLogItem struct {
		OperatorID   string      // 操作人编号
		OperatorType string      // 操作人类型；DRIVER=司机，ADMIN=管理员
		OperatorName string      // 操作人名称
		Title        string      // 标题
		Content      string      // 内容
		CreatedAt    *gtime.Time // 创建时间
	}
)

type (
	DriverApplicationReviewByAdminIn struct {
		AdminID       string // 管理员编号
		ApplicationID string // 申请编号
		Status        string // 状态；APPROVED=已通过，REJECTED=已驳回
		RejectReason  string // 驳回原因
	}
	DriverApplicationReviewByAdminOut struct{}
)

type (
	DriverApplicationSubmitIn struct {
		DriverID                 string      // 司机编号
		RegionID                 string      // 区域编号
		Name                     string      // 名称
		Gender                   string      // 性别；MALE=男，FEMALE=女
		Address                  string      // 住址
		IDCardNumber             string      // 身份证号码
		IDCardStartDate          *gtime.Time // 身份证有效期起始日期
		IDCardEndDate            *gtime.Time // 身份证有效期结束日期
		IDCardIsLongterm         bool        // 身份证是否长期
		IDCardPortrait           string      // 身份证人像面照片
		IDCardNational           string      // 身份证国徽面照片
		IDCardHandheld           string      // 身份证手持照片
		DriverLicenseType        string      // 驾驶证类型
		DriverLicenseIssueDate   *gtime.Time // 驾驶证领取日期
		DriverLicenseExpiryDate  *gtime.Time // 驾驶证到期日期
		DriverLicenseIsLongterm  bool        // 驾驶证是否长期
		DriverLicenseOriginal    string      // 驾驶证正本照片
		DriverLicenseCopy        string      // 驾驶证副本照片
		NoCriminalLetter         string      // 无犯罪记录证明照片
		UrgentContactPhoneNumber string      // 紧急联系人手机号码
		UrgentContactName        string      // 紧急联系人名称
	}
	DriverApplicationSubmitOut struct {
		ApplicationID string // 申请编号
	}
)

type (
	DriverAvailableInfoIn struct {
		DriverID string // 司机编号
		RegionID string // 区域编号
	}
	DriverAvailableInfoOut struct {
		Name    string  // 名称
		Rate    float64 // 评分
		Status  bool    // 状态；true=可接单，false=不可接单
		Version int     // 版本
	}
)

type (
	DriverAvailableListIn struct {
		RegionID  string  // 区域编号
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
	DriverAvailableListOut struct {
		List []*DriverAvailableItem // 列表
	}
	DriverAvailableItem struct {
		DriverID string  // 司机编号
		Name     string  // 名称
		Rate     float64 // 评分
		Distance float64 // 距离；单位：公里
		Version  int     // 版本
	}
)

type (
	DriverDocumentInfoIn struct {
		DriverID string // 司机编号
	}
	DriverDocumentInfoOut struct {
		IDCardNumber            string      // 身份证号码
		IDCardStartDate         *gtime.Time // 身份证有效期起始日期
		IDCardEndDate           *gtime.Time // 身份证有效期结束日期
		IDCardIsLongterm        bool        // 身份证是否长期
		IDCardPortrait          string      // 身份证人像面照片
		IDCardNational          string      // 身份证国徽面照片
		IDCardHandheld          string      // 身份证手持照片
		DriverLicenseType       string      // 驾驶证类型
		DriverLicenseIssueDate  *gtime.Time // 驾驶证领取日期
		DriverLicenseExpiryDate *gtime.Time // 驾驶证到期日期
		DriverLicenseIsLongterm bool        // 驾驶证是否长期
		DriverLicenseOriginal   string      // 驾驶证正本照片
		DriverLicenseCopy       string      // 驾驶证副本照片
		NoCriminalLetter        string      // 无犯罪记录证明照片
		Version                 int         // 版本
	}
)

type (
	DriverDocumentInfoByAdminIn struct {
		DriverID string // 司机编号
	}
	DriverDocumentInfoByAdminOut struct {
		IDCardNumber            string      // 身份证号码
		IDCardStartDate         *gtime.Time // 身份证有效期起始日期
		IDCardEndDate           *gtime.Time // 身份证有效期结束日期
		IDCardIsLongterm        bool        // 身份证是否长期
		IDCardPortrait          string      // 身份证人像面照片
		IDCardNational          string      // 身份证国徽面照片
		IDCardHandheld          string      // 身份证手持照片
		DriverLicenseType       string      // 驾驶证类型
		DriverLicenseIssueDate  *gtime.Time // 驾驶证领取日期
		DriverLicenseExpiryDate *gtime.Time // 驾驶证到期日期
		DriverLicenseIsLongterm bool        // 驾驶证是否长期
		DriverLicenseOriginal   string      // 驾驶证正本照片
		DriverLicenseCopy       string      // 驾驶证副本照片
		NoCriminalLetter        string      // 无犯罪记录证明照片
	}
)

type (
	DriverEmploymentInfoIn struct {
		EmploymentID string // 用工编号
	}
	DriverEmploymentInfoOut struct {
		RegionID        string  // 区域编号
		EmploymentType  string  // 用工类型；FULL_TIME=全职，PART_TIME=兼职
		MonthlyFee      float64 // 包月费用；单位：元/月
		CommissionRatio float64 // 抽成比例；单位：百分比/单
		CommissionFee   float64 // 抽成费用；单位：元/单
		Status          bool    // 状态；true=启用，false=禁用
		Version         int     // 版本
	}
)

type (
	DriverEmploymentListIn struct {
		RegionID string // 区域编号
	}
	DriverEmploymentListOut struct {
		List []*DriverEmploymentItem // 列表
	}
	DriverEmploymentItem struct {
		EmploymentID    string  // 用工编号
		EmploymentType  string  // 用工类型；FULL_TIME=全职，PART_TIME=兼职
		MonthlyFee      float64 // 包月费用；单位：元/月
		CommissionRatio float64 // 抽成比例；单位：百分比/单
		CommissionFee   float64 // 抽成费用；单位：元/单
		Status          bool    // 状态；true=启用，false=禁用
		Version         int     // 版本
	}
)

type (
	DriverEmploymentSignupIn struct {
		DriverID     string // 司机编号
		EmploymentID string // 用工编号
		Months       int    // 月数
	}
	DriverEmploymentSignupOut struct {
		TotalFee float64 // 总费用；单位：元
		PayInfo  string  // 支付信息
	}
)

type (
	DriverEmploymentSignupInfoIn struct {
		DriverID string // 司机编号
		RegionID string // 区域编号
	}
	DriverEmploymentSignupInfoOut struct {
		EmploymentID    string      // 用工编号
		EmploymentType  string      // 用工类型；FULL_TIME=全职，PART_TIME=兼职
		MonthlyFee      float64     // 包月费用；单位：元/月
		CommissionRatio float64     // 抽成比例；单位：百分比/单
		CommissionFee   float64     // 抽成费用；单位：元/单
		ExpiredAt       *gtime.Time // 到期时间
		Status          string      // 状态；SIGNED=已签约，UNSIGNED=未签约，EXPIRED=已过期
		Version         int         // 版本
	}
)

type (
	DriverEmploymentSignupLogListIn struct {
		DriverID string // 司机编号
		RegionID string // 区域编号
		PageNo   int    // 页码
		PageSize int    // 每页条数
	}
	DriverEmploymentSignupLogListOut struct {
		List       []*DriverEmploymentSignupLogItem // 列表
		TotalCount int                              // 总数
	}
	DriverEmploymentSignupLogItem struct {
		OperatorID   string      // 操作人编号
		OperatorType string      // 操作人类型；DRIVER=司机，ADMIN=管理员
		Content      string      // 内容
		CreatedAt    *gtime.Time // 创建时间
	}
)

type (
	DriverInfoIn struct {
		DriverID string // 司机编号
	}
	DriverInfoOut struct {
		PhoneNumber   string  // 手机号码
		Name          string  // 名称
		Gender        string  // 性别；MALE=男，FEMALE=女
		Address       string  // 住址
		Rate          float64 // 评分
		ServiceCount  int     // 服务次数
		ApplicationID string  // 申请编号
		TokenID       string  // 令牌编号
		SessionKey    string  // 会话密钥
		Status        string  // 状态；UNJOINED=未入驻，NORMAL=正常，DISABLED=已禁用
		DisableReason string  // 禁用原因
		Version       int     // 版本
	}
)

type (
	DriverInfoByPhoneNumberIn struct {
		PhoneNumber string // 手机号码
	}
	DriverInfoByPhoneNumberOut struct {
		DriverID      string  // 司机编号
		Name          string  // 名称
		Gender        string  // 性别；MALE=男，FEMALE=女
		Address       string  // 住址
		Rate          float64 // 评分
		ServiceCount  int     // 服务次数
		ApplicationID string  // 申请编号
		TokenID       string  // 令牌编号
		SessionKey    string  // 会话密钥
		Status        string  // 状态；UNJOINED=未入驻，NORMAL=正常，DISABLED=已禁用
		DisableReason string  // 禁用原因
		Version       int     // 版本
	}
)

type (
	DriverListByAdminIn struct {
		StartAt                *gtime.Time // 开始时间
		EndAt                  *gtime.Time // 结束时间
		Keyword                string      // 司机编号/手机号码/名称
		RegionID               string      // 区域编号
		EmploymentType         string      // 用工类型；FULL_TIME=全职，PART_TIME=兼职
		EmploymentSignupStatus string      // 用工签约状态；SIGNED=已签约，UNSIGNED=未签约，EXPIRED=已过期
		Status                 string      // 状态；UNJOINED=未入驻，NORMAL=正常，DISABLED=已禁用
		PageNo                 int         // 页码
		PageSize               int         // 每页条数
	}
	DriverListByAdminOut struct {
		List       []*DriverItemByAdmin // 列表
		TotalCount int                  // 总数
	}
	DriverItemByAdmin struct {
		DriverID               string      // 司机编号
		RegionID               string      // 区域编号
		RegionName             string      // 区域名称
		PhoneNumber            string      // 手机号码
		Name                   string      // 名称
		Gender                 string      // 性别；MALE=男，FEMALE=女
		Rate                   float64     // 评分
		ServiceCount           int         // 服务次数
		Balance                float64     // 余额；单位：元
		EmploymentType         string      // 用工类型；FULL_TIME=全职，PART_TIME=兼职
		EmploymentSignupStatus string      // 用工签约状态；SIGNED=已签约，UNSIGNED=未签约，EXPIRED=已过期
		ExpiredAt              *gtime.Time // 到期时间
		Status                 string      // 状态；UNJOINED=未入驻，NORMAL=正常，DISABLED=已禁用
		DisableReason          string      // 禁用原因
		CreatedAt              *gtime.Time // 创建时间
	}
)

type (
	DriverListeningChangeIn struct {
		DriverID  string  // 司机编号
		Longitude float64 // 经度
		Latitude  float64 // 纬度
		Status    bool    // 状态；true=开启，false=关闭
	}
	DriverListeningChangeOut struct{}
)

type (
	DriverLocationInfoIn struct {
		DriverID string // 司机编号
	}
	DriverLocationInfoOut struct {
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
)

type (
	DriverLocationReportIn struct {
		DriverID  string  // 司机编号
		Longitude float64 // 经度
		Latitude  float64 // 纬度
		Timestamp int64   // 时间戳；单位：毫秒
	}
	DriverLocationReportOut struct{}
)

type (
	DriverOrderCancelIn struct {
		DriverID string // 司机编号
		Date     string // 日期
	}
	DriverOrderCancelOut struct {
		CancelCountLeft int // 剩余取消次数
	}
)

type (
	DriverRegionInfoIn struct {
		DriverID string // 司机编号
		RegionID string // 区域编号
	}
	DriverRegionInfoOut struct {
		RegionID string // 区域编号
		Version  int    // 版本
	}
)

type (
	DriverStatisticsDailyInfoIn struct {
		DriverID string // 司机编号
		Date     string // 日期
	}
	DriverStatisticsDailyInfoOut struct {
		Date           string  // 日期
		OrderCount     int     // 订单数
		IncomeAmount   float64 // 收入金额；单位：元
		OnlineDuration float64 // 在线时长；单位：小时
		Version        int     // 版本
	}
)

type (
	DriverWechatLoginIn struct {
		Code          string // 凭证
		EncryptedData string // 加密数据
		IV            string // 初始化向量
	}
	DriverWechatLoginOut struct {
		Token      string    // 令牌
		Expires    time.Time // 到期时间
		SessionKey string    // 会话密钥
	}
)

type (
	DriverWorkInfoIn struct {
		DriverID string // 司机编号
	}
	DriverWorkInfoOut struct {
		RegionID    string // 区域编号
		OrderID     string // 订单编号
		IsOnline    bool   // 是否在线
		IsListening bool   // 是否听单
		Status      string // 状态；IDLE=空闲，PENDING_ACCEPT=待接单，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地
		Version     int    // 版本
	}
)
