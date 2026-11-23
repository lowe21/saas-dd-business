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
	IDriver interface {
		// AccountInfo 司机账户信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//
		// 返回:
		//   - out.Balance: 余额；单位：元
		//   - out.WithdrawingAmount: 提现中金额；单位：元
		//   - out.WithdrawnAmount: 已提现金额；单位：元
		//   - out.TotalOrderCount: 总订单数
		//   - out.TotalIncomeAmount: 总收入金额；单位：元
		//   - out.Version: 乐观锁版本号
		//   - err: 错误
		AccountInfo(ctx context.Context, in *dto.DriverAccountInfoIn) (out *dto.DriverAccountInfoOut, err error)
		// AccountInfoOrNil 司机账户信息，不存在则返回nil
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//
		// 返回:
		//   - out.Balance: 余额；单位：元
		//   - out.WithdrawingAmount: 提现中金额；单位：元
		//   - out.WithdrawnAmount: 已提现金额；单位：元
		//   - out.TotalOrderCount: 总订单数
		//   - out.TotalIncomeAmount: 总收入金额；单位：元
		//   - out.Version: 乐观锁版本号
		//   - err: 错误
		AccountInfoOrNil(ctx context.Context, in *dto.DriverAccountInfoIn) (out *dto.DriverAccountInfoOut, err error)
		// ApplicationInfo 司机申请入驻信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.ApplicationID: 申请编号
		//
		// 返回:
		//   - out.DriverID: 司机编号
		//   - out.RegionID: 区域编号
		//   - out.Name: 名称
		//   - out.Gender: 性别；MALE=男，FEMALE=女
		//   - out.Address: 住址
		//   - out.IDCardNumber: 身份证号码
		//   - out.IDCardStartDate: 身份证有效期起始日期
		//   - out.IDCardEndDate: 身份证有效期结束日期
		//   - out.IDCardIsLongterm: 身份证是否长期
		//   - out.IDCardPortrait: 身份证人像面照片
		//   - out.IDCardNational: 身份证国徽面照片
		//   - out.IDCardHandheld: 身份证手持照片
		//   - out.DriverLicenseType: 驾驶证类型
		//   - out.DriverLicenseIssueDate: 驾驶证领取日期
		//   - out.DriverLicenseExpiryDate: 驾驶证到期日期
		//   - out.DriverLicenseIsLongterm: 驾驶证是否长期
		//   - out.DriverLicenseOriginal: 驾驶证正本照片
		//   - out.DriverLicenseCopy: 驾驶证副本照片
		//   - out.NoCriminalLetter: 无犯罪记录证明照片
		//   - out.UrgentContactPhoneNumber: 紧急联系人手机号码
		//   - out.UrgentContactName: 紧急联系人名称
		//   - out.Status: 状态；REVIEWING=审核中，APPROVED=已通过，REJECTED=已驳回
		//   - out.RejectReason: 驳回原因
		//   - out.ReviewerID: 审核人编号
		//   - out.ReviewerName: 审核人名称
		//   - out.ReviewedAt: 审核时间
		//   - out.CreatedAt: 创建时间
		//   - out.Version: 乐观锁版本号
		//   - err: 错误
		ApplicationInfo(ctx context.Context, in *dto.DriverApplicationInfoIn) (out *dto.DriverApplicationInfoOut, err error)
		// ApplicationInfoOrNil 司机申请入驻信息，不存在则返回nil
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.ApplicationID: 申请编号
		//
		// 返回:
		//   - out.DriverID: 司机编号
		//   - out.RegionID: 区域编号
		//   - out.Name: 名称
		//   - out.Gender: 性别；MALE=男，FEMALE=女
		//   - out.Address: 住址
		//   - out.IDCardNumber: 身份证号码
		//   - out.IDCardStartDate: 身份证有效期起始日期
		//   - out.IDCardEndDate: 身份证有效期结束日期
		//   - out.IDCardIsLongterm: 身份证是否长期
		//   - out.IDCardPortrait: 身份证人像面照片
		//   - out.IDCardNational: 身份证国徽面照片
		//   - out.IDCardHandheld: 身份证手持照片
		//   - out.DriverLicenseType: 驾驶证类型
		//   - out.DriverLicenseIssueDate: 驾驶证领取日期
		//   - out.DriverLicenseExpiryDate: 驾驶证到期日期
		//   - out.DriverLicenseIsLongterm: 驾驶证是否长期
		//   - out.DriverLicenseOriginal: 驾驶证正本照片
		//   - out.DriverLicenseCopy: 驾驶证副本照片
		//   - out.NoCriminalLetter: 无犯罪记录证明照片
		//   - out.UrgentContactPhoneNumber: 紧急联系人手机号码
		//   - out.UrgentContactName: 紧急联系人名称
		//   - out.Status: 状态；REVIEWING=审核中，APPROVED=已通过，REJECTED=已驳回
		//   - out.RejectReason: 驳回原因
		//   - out.ReviewerID: 审核人编号
		//   - out.ReviewerName: 审核人名称
		//   - out.ReviewedAt: 审核时间
		//   - out.CreatedAt: 创建时间
		//   - out.Version: 乐观锁版本号
		//   - err: 错误
		ApplicationInfoOrNil(ctx context.Context, in *dto.DriverApplicationInfoIn) (out *dto.DriverApplicationInfoOut, err error)
		// ApplicationInfoByUser 司机申请入驻信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.ApplicationID: 申请编号
		//
		// 返回:
		//   - out.RegionID: 区域编号
		//   - out.Name: 名称
		//   - out.Gender: 性别；MALE=男，FEMALE=女
		//   - out.Address: 住址
		//   - out.IDCardNumber: 身份证号码
		//   - out.IDCardStartDate: 身份证有效期起始日期
		//   - out.IDCardEndDate: 身份证有效期结束日期
		//   - out.IDCardIsLongterm: 身份证是否长期
		//   - out.IDCardPortrait: 身份证人像面照片
		//   - out.IDCardNational: 身份证国徽面照片
		//   - out.IDCardHandheld: 身份证手持照片
		//   - out.DriverLicenseType: 驾驶证类型
		//   - out.DriverLicenseIssueDate: 驾驶证领取日期
		//   - out.DriverLicenseExpiryDate: 驾驶证到期日期
		//   - out.DriverLicenseIsLongterm: 驾驶证是否长期
		//   - out.DriverLicenseOriginal: 驾驶证正本照片
		//   - out.DriverLicenseCopy: 驾驶证副本照片
		//   - out.NoCriminalLetter: 无犯罪记录证明照片
		//   - out.UrgentContactPhoneNumber: 紧急联系人手机号码
		//   - out.UrgentContactName: 紧急联系人名称
		//   - out.Status: 状态；REVIEWING=审核中，APPROVED=已通过，REJECTED=已驳回
		//   - out.RejectReason: 驳回原因
		//   - out.ReviewerID: 审核人编号
		//   - out.ReviewerName: 审核人名称
		//   - out.ReviewedAt: 审核时间
		//   - out.CreatedAt: 创建时间
		//   - out.Version: 乐观锁版本号
		//   - err: 错误
		ApplicationInfoByUser(ctx context.Context, in *dto.DriverApplicationInfoByDriverIn) (out *dto.DriverApplicationInfoByDriverOut, err error)
		// ApplicationLog 司机入驻申请日志
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.ApplicationID: 申请编号
		//
		// 返回:
		//   - out.List: 列表
		//   - err: 错误
		ApplicationLog(ctx context.Context, in *dto.DriverApplicationLogIn) (out *dto.DriverApplicationLogOut, err error)
		// ApplicationSubmit 司机提交入驻申请
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.RegionID: 区域编号
		//   - in.Name: 名称
		//   - in.Gender: 性别；MALE=男，FEMALE=女
		//   - in.Address: 住址
		//   - in.IDCardNumber: 身份证号码
		//   - in.IDCardStartDate: 身份证有效期起始日期
		//   - in.IDCardEndDate: 身份证有效期结束日期
		//   - in.IDCardIsLongterm: 身份证是否长期
		//   - in.IDCardPortrait: 身份证人像面照片
		//   - in.IDCardNational: 身份证国徽面照片
		//   - in.IDCardHandheld: 身份证手持照片
		//   - in.DriverLicenseType: 驾驶证类型
		//   - in.DriverLicenseIssueDate: 驾驶证领取日期
		//   - in.DriverLicenseExpiryDate: 驾驶证到期日期
		//   - in.DriverLicenseIsLongterm: 驾驶证是否长期
		//   - in.DriverLicenseOriginal: 驾驶证正本照片
		//   - in.DriverLicenseCopy: 驾驶证副本照片
		//   - in.NoCriminalLetter: 无犯罪记录证明照片
		//   - in.UrgentContactPhoneNumber: 紧急联系人手机号码
		//   - in.UrgentContactName: 紧急联系人名称
		//
		// 返回:
		//   - out.ApplicationID: 申请编号
		//   - err: 错误
		ApplicationSubmit(ctx context.Context, in *dto.DriverApplicationSubmitIn) (out *dto.DriverApplicationSubmitOut, err error)
		// GetLocation 获取司机定位
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//
		// 返回:
		//   - out.Longitude: 经度
		//   - out.Latitude: 纬度
		//   - err: 错误
		GetLocation(ctx context.Context, in *dto.DriverGetLocationIn) (out *dto.DriverGetLocationOut, err error)
		// GetLocationOrNil 获取司机定位，不存在则返回nil
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//
		// 返回:
		//   - out.Longitude: 经度
		//   - out.Latitude: 纬度
		//   - err: 错误
		GetLocationOrNil(ctx context.Context, in *dto.DriverGetLocationIn) (out *dto.DriverGetLocationOut, err error)
		// Info 司机信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//
		// 返回:
		//   - out.PhoneNumber: 手机号码
		//   - out.Name: 名称
		//   - out.Gender: 性别；MALE=男，FEMALE=女
		//   - out.Address: 住址
		//   - out.Rate: 评分
		//   - out.ServiceCount: 服务次数
		//   - out.ApplicationID: 申请编号
		//   - out.TokenID: 令牌编号
		//   - out.SessionKey: 会话密钥
		//   - out.Status: 状态；UNJOINED=未入驻，NORMAL=正常，DISABLED=已禁用
		//   - out.DisableReason: 禁用原因
		//   - out.Version: 乐观锁版本号
		//   - err: 错误
		Info(ctx context.Context, in *dto.DriverInfoIn) (out *dto.DriverInfoOut, err error)
		// InfoOrNil 司机信息，不存在则返回nil
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//
		// 返回:
		//   - out.PhoneNumber: 手机号码
		//   - out.Name: 名称
		//   - out.Gender: 性别；MALE=男，FEMALE=女
		//   - out.Address: 住址
		//   - out.Rate: 评分
		//   - out.ServiceCount: 服务次数
		//   - out.ApplicationID: 申请编号
		//   - out.TokenID: 令牌编号
		//   - out.SessionKey: 会话密钥
		//   - out.Status: 状态；UNJOINED=未入驻，NORMAL=正常，DISABLED=已禁用
		//   - out.DisableReason: 禁用原因
		//   - out.Version: 乐观锁版本号
		//   - err: 错误
		InfoOrNil(ctx context.Context, in *dto.DriverInfoIn) (out *dto.DriverInfoOut, err error)
		// ListeningChange 司机听单状态变更
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.Longitude: 经度
		//   - in.Latitude: 纬度
		//   - in.Status: 状态；true=开启，false=关闭
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		ListeningChange(ctx context.Context, in *dto.DriverListeningChangeIn) (out *dto.DriverListeningChangeOut, err error)
		// RegionInfo 司机区域信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.RegionID: 区域编号
		//
		// 返回:
		//   - out.ID: 自增编号
		//   - out.RegionID: 区域编号
		//   - out.Version: 乐观锁版本号
		//   - err: 错误
		RegionInfo(ctx context.Context, in *dto.DriverRegionInfoIn) (out *dto.DriverRegionInfoOut, err error)
		// RegionInfoOrNil 司机区域信息，不存在则返回nil
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.RegionID: 区域编号
		//
		// 返回:
		//   - out.ID: 自增编号
		//   - out.RegionID: 区域编号
		//   - out.Version: 乐观锁版本号
		//   - err: 错误
		RegionInfoOrNil(ctx context.Context, in *dto.DriverRegionInfoIn) (out *dto.DriverRegionInfoOut, err error)
		// SetLocation 设置司机定位
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.Longitude: 经度
		//   - in.Latitude: 纬度
		//   - in.Timestamp: 时间戳；单位：毫秒
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		SetLocation(ctx context.Context, in *dto.DriverSetLocationIn) (out *dto.DriverSetLocationOut, err error)
		// StatisticsDailyInfo 司机每日统计信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.Date: 日期
		//
		// 返回:
		//   - out.Date: 日期
		//   - out.OrderCount: 订单数
		//   - out.IncomeAmount: 收入金额；单位：元
		//   - out.OnlineDuration: 在线时长；单位：小时
		//   - out.Version: 乐观锁版本号
		//   - err: 错误
		StatisticsDailyInfo(ctx context.Context, in *dto.DriverStatisticsDailyInfoIn) (out *dto.DriverStatisticsDailyInfoOut, err error)
		// WorkInfo 司机工作信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//
		// 返回:
		//   - out.OrderID: 订单编号
		//   - out.RegionID: 区域编号
		//   - out.IsOnline: 是否在线
		//   - out.Status: 状态；NOT_LISTENING=未听单，LISTENING=听单中，ACCEPTED=已接单，READIED=已就位，WAITING=等候中，DRIVING=行驶中，WAITING_MIDWAY=中途等候，ARRIVED=已到达
		//   - out.Version: 乐观锁版本号
		//   - err: 错误
		WorkInfo(ctx context.Context, in *dto.DriverWorkInfoIn) (out *dto.DriverWorkInfoOut, err error)
	}
)

var (
	localDriver IDriver
)

func Driver() IDriver {
	if localDriver == nil {
		panic("implement not found for interface IDriver, forgot register?")
	}
	return localDriver
}

func RegisterDriver(i IDriver) {
	localDriver = i
}
