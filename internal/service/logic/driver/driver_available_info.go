package driver

import (
	"context"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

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
func (d *Driver) AvailableInfo(ctx context.Context, in *dto.DriverAvailableInfoIn) (out *dto.DriverAvailableInfoOut, err error) {
	defer func() {
		if err == nil && out == nil {
			out = &dto.DriverAvailableInfoOut{}
		}
	}()

	driverInfoOut, err := service.Driver().InfoOrNil(ctx, &dto.DriverInfoIn{
		DriverID: in.DriverID,
	})
	if err != nil || driverInfoOut == nil {
		return
	}
	if driverInfoOut.Status != constant.DriverStatusNormal {
		return
	}

	driverWorkInfoOut, err := service.Driver().WorkInfo(ctx, &dto.DriverWorkInfoIn{
		DriverID: in.DriverID,
	})
	if err != nil {
		return
	}
	if driverWorkInfoOut.RegionID != in.RegionID || !driverWorkInfoOut.IsListening || driverWorkInfoOut.Status != constant.DriverWorkStatusIdle {
		return
	}

	driverEmploymentSignupInfoOut, err := service.Driver().EmploymentSignupInfo(ctx, &dto.DriverEmploymentSignupInfoIn{
		DriverID: in.DriverID,
		RegionID: in.RegionID,
	})
	if err != nil {
		return
	}
	if driverEmploymentSignupInfoOut.Status != constant.DriverEmploymentSignupStatusSigned {
		return
	}

	driverAccountInfoOut, err := service.Driver().AccountInfo(ctx, &dto.DriverAccountInfoIn{
		DriverID: in.DriverID,
	})
	if err != nil {
		return
	}
	if driverAccountInfoOut.Balance < constant.DriverAccountMinBalance {
		return
	}

	return &dto.DriverAvailableInfoOut{
		Name:    driverInfoOut.Name,
		Rate:    driverInfoOut.Rate,
		Status:  true,
		Version: driverWorkInfoOut.Version,
	}, nil
}
