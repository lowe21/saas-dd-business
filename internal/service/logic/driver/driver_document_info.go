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
func (d *Driver) DocumentInfo(ctx context.Context, in *dto.DriverDocumentInfoIn) (out *dto.DriverDocumentInfoOut, err error) {
	out, err = service.Driver().DocumentInfoOrNil(ctx, in)
	if err != nil {
		return
	}
	if out == nil {
		err = errcode.New(errcode.ErrNotFound, "司机证件信息不存在")
	}

	return
}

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
func (d *Driver) DocumentInfoOrNil(ctx context.Context, in *dto.DriverDocumentInfoIn) (out *dto.DriverDocumentInfoOut, err error) {
	entity, err := model.FindOne[po.DriverDocument](ctx, dao.DriverDocument, model.WithUK(gdb.Map{
		dao.DriverDocument.DriverId: in.DriverID,
	}))
	if err != nil || entity == nil {
		return
	}

	return &dto.DriverDocumentInfoOut{
		IDCardNumber:            entity.IdCardNumber,
		IDCardStartDate:         entity.IdCardStartDate,
		IDCardEndDate:           entity.IdCardEndDate,
		IDCardIsLongterm:        gconv.Bool(entity.IdCardIsLongterm),
		IDCardPortrait:          entity.IdCardPortrait,
		IDCardNational:          entity.IdCardNational,
		IDCardHandheld:          entity.IdCardHandheld,
		DriverLicenseType:       entity.DriverLicenseType,
		DriverLicenseIssueDate:  entity.DriverLicenseIssueDate,
		DriverLicenseExpiryDate: entity.DriverLicenseExpiryDate,
		DriverLicenseIsLongterm: gconv.Bool(entity.DriverLicenseIsLongterm),
		DriverLicenseOriginal:   entity.DriverLicenseOriginal,
		DriverLicenseCopy:       entity.DriverLicenseCopy,
		NoCriminalLetter:        entity.NoCriminalLetter,
		Version:                 entity.Version,
	}, nil
}
