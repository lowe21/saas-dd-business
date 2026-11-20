package driver

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// ApplicationInfo 司机申请入驻信息
//
// 参数:
//   - ctx: 上下文
//   - in.ApplicationID: 申请编号
//   - in.DriverID: 司机编号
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
func (d *Driver) ApplicationInfo(ctx context.Context, in *dto.DriverApplicationInfoIn) (out *dto.DriverApplicationInfoOut, err error) {
	out, err = service.Driver().ApplicationInfoOrNil(ctx, in)
	if err != nil {
		return
	}
	if out == nil {
		err = errcode.New(errcode.ErrValidationFailed, "司机入驻申请不存在")
	}

	return
}

// ApplicationInfoOrNil 司机申请入驻信息，不存在则返回nil
//
// 参数:
//   - ctx: 上下文
//   - in.ApplicationID: 申请编号
//   - in.DriverID: 司机编号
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
func (d *Driver) ApplicationInfoOrNil(ctx context.Context, in *dto.DriverApplicationInfoIn) (out *dto.DriverApplicationInfoOut, err error) {
	entity, err := model.FindOne[po.DriverApplication](ctx, dao.DriverApplication, model.WithUK(gdb.Map{
		dao.DriverApplication.ApplicationId: in.ApplicationID,
	}))
	if err != nil || entity == nil {
		return
	}
	if in.DriverID != "" && in.DriverID != entity.DriverId {
		return
	}

	return &dto.DriverApplicationInfoOut{
		DriverID:                 entity.DriverId,
		RegionID:                 entity.RegionId,
		Name:                     entity.Name,
		Gender:                   entity.Gender,
		Address:                  entity.Address,
		IDCardNumber:             entity.IdCardNumber,
		IDCardStartDate:          entity.IdCardStartDate,
		IDCardEndDate:            entity.IdCardEndDate,
		IDCardIsLongterm:         gconv.Bool(entity.IdCardIsLongterm),
		IDCardPortrait:           entity.IdCardPortrait,
		IDCardNational:           entity.IdCardNational,
		IDCardHandheld:           entity.IdCardHandheld,
		DriverLicenseType:        entity.DriverLicenseType,
		DriverLicenseIssueDate:   entity.DriverLicenseIssueDate,
		DriverLicenseExpiryDate:  entity.DriverLicenseExpiryDate,
		DriverLicenseIsLongterm:  gconv.Bool(entity.DriverLicenseIsLongterm),
		DriverLicenseOriginal:    entity.DriverLicenseOriginal,
		DriverLicenseCopy:        entity.DriverLicenseCopy,
		NoCriminalLetter:         entity.NoCriminalLetter,
		UrgentContactPhoneNumber: entity.UrgentContactPhoneNumber,
		UrgentContactName:        entity.UrgentContactName,
		Status:                   entity.Status,
		RejectReason:             entity.RejectReason,
		ReviewerID:               entity.ReviewerId,
		ReviewerName:             entity.ReviewerName,
		ReviewedAt:               entity.ReviewedAt,
		CreatedAt:                entity.CreatedAt,
		Version:                  entity.Version,
	}, nil
}
