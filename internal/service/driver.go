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
		//   - out.Version: 版本
		//   - err: 错误
		AccountInfo(ctx context.Context, in *dto.DriverAccountInfoIn) (out *dto.DriverAccountInfoOut, err error)
		// AccountInfoByAdmin 司机账户信息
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
		//   - err: 错误
		AccountInfoByAdmin(ctx context.Context, in *dto.DriverAccountInfoByAdminIn) (out *dto.DriverAccountInfoByAdminOut, err error)
		// AccountLogList 司机账户日志列表
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.PageNo: 页码
		//   - in.PageSize: 每页条数
		//
		// 返回:
		//   - out.List: 列表
		//   - out.TotalCount: 总数
		//   - err: 错误
		AccountLogList(ctx context.Context, in *dto.DriverAccountLogListIn) (out *dto.DriverAccountLogListOut, err error)
		// ApplicationDetails 司机入驻申请详情
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//
		// 返回:
		//   - out.Info: 申请信息
		//   - out.LogList: 日志列表
		//   - err: 错误
		ApplicationDetails(ctx context.Context, in *dto.DriverApplicationDetailsIn) (out *dto.DriverApplicationDetailsOut, err error)
		// ApplicationInfo 司机入驻申请信息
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
		//   - out.Version: 版本
		//   - err: 错误
		ApplicationInfo(ctx context.Context, in *dto.DriverApplicationInfoIn) (out *dto.DriverApplicationInfoOut, err error)
		// ApplicationInfoOrNil 司机入驻申请信息，不存在则返回nil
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
		//   - out.Version: 版本
		//   - err: 错误
		ApplicationInfoOrNil(ctx context.Context, in *dto.DriverApplicationInfoIn) (out *dto.DriverApplicationInfoOut, err error)
		// ApplicationInfoByAdmin 司机入驻申请信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.ApplicationID: 申请编号
		//
		// 返回:
		//   - out.RegionName: 区域名称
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
		//   - out.ReviewerName: 审核人名称
		//   - out.ReviewedAt: 审核时间
		//   - out.CreatedAt: 创建时间
		//   - err: 错误
		ApplicationInfoByAdmin(ctx context.Context, in *dto.DriverApplicationInfoByAdminIn) (out *dto.DriverApplicationInfoByAdminOut, err error)
		// ApplicationListByAdmin 司机入驻申请列表
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.StartAt: 开始时间
		//   - in.EndAt: 结束时间
		//   - in.Keyword: 申请编号/名称
		//   - in.RegionID: 区域编号
		//   - in.Status: 状态；REVIEWING=审核中，APPROVED=已通过，REJECTED=已驳回
		//   - in.PageNo: 页码
		//   - in.PageSize: 每页条数
		//
		// 返回:
		//   - out.List: 列表
		//   - out.TotalCount: 总数
		//   - err: 错误
		ApplicationListByAdmin(ctx context.Context, in *dto.DriverApplicationListByAdminIn) (out *dto.DriverApplicationListByAdminOut, err error)
		// ApplicationLogList 司机入驻申请日志列表
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.ApplicationID: 申请编号
		//
		// 返回:
		//   - out.List: 列表
		//   - err: 错误
		ApplicationLogList(ctx context.Context, in *dto.DriverApplicationLogListIn) (out *dto.DriverApplicationLogListOut, err error)
		// ApplicationReviewByAdmin 司机入驻申请审核
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.AdminID: 管理员编号
		//   - in.ApplicationID: 申请编号
		//   - in.Status: 状态；APPROVED=已通过，REJECTED=已驳回
		//   - in.RejectReason: 驳回原因
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		ApplicationReviewByAdmin(ctx context.Context, in *dto.DriverApplicationReviewByAdminIn) (out *dto.DriverApplicationReviewByAdminOut, err error)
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
		// AvailableInfo 可接单司机信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.RegionID: 区域编号
		//
		// 返回:
		//   - out.Name: 名称
		//   - out.Rate: 评分
		//   - out.Status: 状态；true=可接单，false=不可接单
		//   - out.Version: 版本
		//   - err: 错误
		AvailableInfo(ctx context.Context, in *dto.DriverAvailableInfoIn) (out *dto.DriverAvailableInfoOut, err error)
		// AvailableList 可接单司机列表
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.RegionID: 区域编号
		//   - in.Longitude: 经度
		//   - in.Latitude: 纬度
		//
		// 返回:
		//   - out.List: 列表
		//   - err: 错误
		AvailableList(ctx context.Context, in *dto.DriverAvailableListIn) (out *dto.DriverAvailableListOut, err error)
		// DocumentInfo 司机证件信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//
		// 返回:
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
		//   - out.Version: 版本
		//   - err: 错误
		DocumentInfo(ctx context.Context, in *dto.DriverDocumentInfoIn) (out *dto.DriverDocumentInfoOut, err error)
		// DocumentInfoOrNil 司机证件信息，不存在则返回nil
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//
		// 返回:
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
		//   - out.Version: 版本
		//   - err: 错误
		DocumentInfoOrNil(ctx context.Context, in *dto.DriverDocumentInfoIn) (out *dto.DriverDocumentInfoOut, err error)
		// DocumentInfoByAdmin 司机证件信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//
		// 返回:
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
		//   - err: 错误
		DocumentInfoByAdmin(ctx context.Context, in *dto.DriverDocumentInfoByAdminIn) (out *dto.DriverDocumentInfoByAdminOut, err error)
		// EmploymentInfo 司机用工信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.EmploymentID: 用工编号
		//
		// 返回:
		//   - out.RegionID: 区域编号
		//   - out.EmploymentType: 用工类型；FULL_TIME=全职，PART_TIME=兼职
		//   - out.MonthlyFee: 包月费用；单位：元/月
		//   - out.CommissionRatio: 抽成比例；单位：百分比/单
		//   - out.CommissionFee: 抽成费用；单位：元/单
		//   - out.Status: 状态；true=启用，false=禁用
		//   - out.Version: 版本
		//   - err: 错误
		EmploymentInfo(ctx context.Context, in *dto.DriverEmploymentInfoIn) (out *dto.DriverEmploymentInfoOut, err error)
		// EmploymentInfoOrNil 司机用工信息，不存在则返回nil
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.EmploymentID: 用工编号
		//
		// 返回:
		//   - out.RegionID: 区域编号
		//   - out.EmploymentType: 用工类型；FULL_TIME=全职，PART_TIME=兼职
		//   - out.MonthlyFee: 包月费用；单位：元/月
		//   - out.CommissionRatio: 抽成比例；单位：百分比/单
		//   - out.CommissionFee: 抽成费用；单位：元/单
		//   - out.Status: 状态；true=启用，false=禁用
		//   - out.Version: 版本
		//   - err: 错误
		EmploymentInfoOrNil(ctx context.Context, in *dto.DriverEmploymentInfoIn) (out *dto.DriverEmploymentInfoOut, err error)
		// EmploymentList 司机用工列表
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.RegionID: 区域编号
		//
		// 返回:
		//   - out.List: 列表
		//   - err: 错误
		EmploymentList(ctx context.Context, in *dto.DriverEmploymentListIn) (out *dto.DriverEmploymentListOut, err error)
		// EmploymentSignup 司机用工签约
		//
		// 参数:
		//   - in.DriverID: 司机编号
		//   - in.EmploymentID: 用工编号
		//   - in.Months: 月数
		//
		// 返回:
		//   - out.TotalFee: 总费用；单位：元
		//   - out.PayInfo: 支付信息
		//   - err: 错误
		EmploymentSignup(ctx context.Context, in *dto.DriverEmploymentSignupIn) (out *dto.DriverEmploymentSignupOut, err error)
		// EmploymentSignupInfo 司机用工签约信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.RegionID: 区域编号
		//
		// 返回:
		//   - out.EmploymentID: 用工编号
		//   - out.EmploymentType: 用工类型；FULL_TIME=全职，PART_TIME=兼职
		//   - out.MonthlyFee: 包月费用；单位：元/月
		//   - out.CommissionRatio: 抽成比例；单位：百分比/单
		//   - out.CommissionFee: 抽成费用；单位：元/单
		//   - out.ExpiredAt: 到期时间
		//   - out.Status: 状态；SIGNED=已签约，UNSIGNED=未签约，EXPIRED=已过期
		//   - out.Version: 版本
		//   - err: 错误
		EmploymentSignupInfo(ctx context.Context, in *dto.DriverEmploymentSignupInfoIn) (out *dto.DriverEmploymentSignupInfoOut, err error)
		// EmploymentSignupLogList 司机用工签约日志列表
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.RegionID: 区域编号
		//   - in.PageNo: 页码
		//   - in.PageSize: 每页条数
		//
		// 返回:
		//   - out.List: 列表
		//   - out.TotalCount: 总数
		//   - err: 错误
		EmploymentSignupLogList(ctx context.Context, in *dto.DriverEmploymentSignupLogListIn) (out *dto.DriverEmploymentSignupLogListOut, err error)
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
		//   - out.Version: 版本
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
		//   - out.Version: 版本
		//   - err: 错误
		InfoOrNil(ctx context.Context, in *dto.DriverInfoIn) (out *dto.DriverInfoOut, err error)
		// InfoByPhoneNumber 司机信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.PhoneNumber: 手机号码
		//
		// 返回:
		//   - out.DriverID: 司机编号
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
		//   - out.Version: 版本
		//   - err: 错误
		InfoByPhoneNumber(ctx context.Context, in *dto.DriverInfoByPhoneNumberIn) (out *dto.DriverInfoByPhoneNumberOut, err error)
		// InfoByPhoneNumberOrNil 司机信息，不存在则返回nil
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.PhoneNumber: 手机号码
		//
		// 返回:
		//   - out.DriverID: 司机编号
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
		//   - out.Version: 版本
		//   - err: 错误
		InfoByPhoneNumberOrNil(ctx context.Context, in *dto.DriverInfoByPhoneNumberIn) (out *dto.DriverInfoByPhoneNumberOut, err error)
		// ListByAdmin 司机列表
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.StartAt: 开始时间
		//   - in.EndAt: 结束时间
		//   - in.Keyword: 司机编号/手机号码/名称
		//   - in.RegionID: 区域编号
		//   - in.EmploymentType: 用工类型；FULL_TIME=全职，PART_TIME=兼职
		//   - in.EmploymentSignupStatus: 用工签约状态；SIGNED=已签约，UNSIGNED=未签约，EXPIRED=已过期
		//   - in.Status: 状态；UNJOINED=未入驻，NORMAL=正常，DISABLED=已禁用
		//   - in.PageNo: 页码
		//   - in.PageSize: 每页条数
		//
		// 返回:
		//   - out.List: 列表
		//   - out.TotalCount: 总数
		//   - err: 错误
		ListByAdmin(ctx context.Context, in *dto.DriverListByAdminIn) (out *dto.DriverListByAdminOut, err error)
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
		// LocationInfo 司机位置信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//
		// 返回:
		//   - out.Longitude: 经度
		//   - out.Latitude: 纬度
		//   - err: 错误
		LocationInfo(ctx context.Context, in *dto.DriverLocationInfoIn) (out *dto.DriverLocationInfoOut, err error)
		// LocationInfoOrNil 司机位置信息，不存在则返回nil
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//
		// 返回:
		//   - out.Longitude: 经度
		//   - out.Latitude: 纬度
		//   - err: 错误
		LocationInfoOrNil(ctx context.Context, in *dto.DriverLocationInfoIn) (out *dto.DriverLocationInfoOut, err error)
		// LocationReport 司机位置上报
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
		LocationReport(ctx context.Context, in *dto.DriverLocationReportIn) (out *dto.DriverLocationReportOut, err error)
		// OrderCancel 司机取消订单
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.Date: 日期
		//
		// 返回:
		//   - out.CancelCountLeft: 剩余取消次数
		//   - err: 错误
		OrderCancel(ctx context.Context, in *dto.DriverOrderCancelIn) (out *dto.DriverOrderCancelOut, err error)
		// RegionInfo 司机区域信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.RegionID: 区域编号
		//
		// 返回:
		//   - out.RegionID: 区域编号
		//   - out.Version: 版本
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
		//   - out.RegionID: 区域编号
		//   - out.Version: 版本
		//   - err: 错误
		RegionInfoOrNil(ctx context.Context, in *dto.DriverRegionInfoIn) (out *dto.DriverRegionInfoOut, err error)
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
		//   - out.Version: 版本
		//   - err: 错误
		StatisticsDailyInfo(ctx context.Context, in *dto.DriverStatisticsDailyInfoIn) (out *dto.DriverStatisticsDailyInfoOut, err error)
		// WechatLogin 司机微信登录
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.Code: 凭证
		//   - in.EncryptedData: 加密数据
		//   - in.IV: 初始化向量
		//
		// 返回:
		//   - out.Token: 令牌
		//   - out.Expires: 到期时间
		//   - out.SessionKey: 会话密钥
		//   - err: 错误
		WechatLogin(ctx context.Context, in *dto.DriverWechatLoginIn) (out *dto.DriverWechatLoginOut, err error)
		// WorkInfo 司机工作信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//
		// 返回:
		//   - out.RegionID: 区域编号
		//   - out.OrderID: 订单编号
		//   - out.IsOnline: 是否在线
		//   - out.IsListening: 是否听单
		//   - out.Status: 状态；IDLE=空闲，PENDING_ACCEPT=待接单，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地
		//   - out.Version: 版本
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
