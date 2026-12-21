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
	IRegion interface {
		// Add 添加区域
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.RegionCode: 区域编码
		//   - in.RegionName: 区域名称
		//   - in.RegionFence: 区域围栏
		//   - in.Status: 状态；true=启用，false=禁用
		//   - in.Sort: 排序
		//
		// 返回:
		//   - out.RegionID: 区域编号
		//   - err: 错误
		Add(ctx context.Context, in *dto.RegionAddIn) (out *dto.RegionAddOut, err error)
		// Edit 编辑区域
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.RegionID: 区域编号
		//   - in.RegionCode: 区域编码
		//   - in.RegionName: 区域名称
		//   - in.RegionFence: 区域围栏
		//   - in.Status: 状态；true=启用，false=禁用
		//   - in.Sort: 排序
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		Edit(ctx context.Context, in *dto.RegionEditIn) (out *dto.RegionEditOut, err error)
		// Fence 区域围栏
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.RegionID: 区域编号
		//
		// 返回:
		//   - out.Polygon: 多边形
		//   - err: 错误
		Fence(ctx context.Context, in *dto.RegionFenceIn) (out *dto.RegionFenceOut, err error)
		// Info 区域信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.RegionID: 区域编号
		//
		// 返回:
		//   - out.RegionCode: 区域编码
		//   - out.RegionName: 区域名称
		//   - out.RegionFence: 区域围栏
		//   - out.ModeID: 模式编号
		//   - out.Status: 状态；true=启用，false=禁用
		//   - out.Sort: 排序
		//   - out.Version: 版本
		//   - err: 错误
		Info(ctx context.Context, in *dto.RegionInfoIn) (out *dto.RegionInfoOut, err error)
		// InfoOrNil 区域信息，不存在则返回nil
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.RegionID: 区域编号
		//
		// 返回:
		//   - out.RegionCode: 区域编码
		//   - out.RegionName: 区域名称
		//   - out.RegionFence: 区域围栏
		//   - out.ModeID: 模式编号
		//   - out.Status: 状态；true=启用，false=禁用
		//   - out.Sort: 排序
		//   - out.Version: 版本
		//   - err: 错误
		InfoOrNil(ctx context.Context, in *dto.RegionInfoIn) (out *dto.RegionInfoOut, err error)
		// InfoByRegionCode 区域信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.RegionCode: 区域编码
		//
		// 返回:
		//   - out.RegionID: 区域编号
		//   - out.RegionName: 区域名称
		//   - out.RegionFence: 区域围栏
		//   - out.ModeID: 模式编号
		//   - out.Status: 状态；true=启用，false=禁用
		//   - out.Sort: 排序
		//   - out.Version: 版本
		//   - err: 错误
		InfoByRegionCode(ctx context.Context, in *dto.RegionInfoByRegionCodeIn) (out *dto.RegionInfoByRegionCodeOut, err error)
		// InfoByRegionCodeOrNil 区域信息，不存在则返回nil
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.RegionCode: 区域编码
		//
		// 返回:
		//   - out.RegionID: 区域编号
		//   - out.RegionName: 区域名称
		//   - out.RegionFence: 区域围栏
		//   - out.ModeID: 模式编号
		//   - out.Status: 状态；true=启用，false=禁用
		//   - out.Sort: 排序
		//   - out.Version: 版本
		//   - err: 错误
		InfoByRegionCodeOrNil(ctx context.Context, in *dto.RegionInfoByRegionCodeIn) (out *dto.RegionInfoByRegionCodeOut, err error)
		// List 区域列表
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.PageNo: 页码
		//   - in.PageSize: 每页条数
		//
		// 返回:
		//   - out.List: 列表
		//   - out.TotalCount: 总数
		//   - err: 错误
		List(ctx context.Context, in *dto.RegionListIn) (out *dto.RegionListOut, err error)
		// Location 区域定位
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.RegionID: 区域编号
		//   - in.Longitude: 经度
		//   - in.Latitude: 纬度
		//
		// 返回:
		//   - out.RegionID: 区域编号
		//   - out.RegionName: 区域名称
		//   - out.ModeID: 模式编号
		//   - err: 错误
		Location(ctx context.Context, in *dto.RegionLocationIn) (out *dto.RegionLocationOut, err error)
		// Option 区域选项
		//
		// 参数:
		//   - ctx: 上下文
		//   - in: 无
		//
		// 返回:
		//   - out.Option: 选项
		//   - err: 错误
		Option(ctx context.Context, _ *dto.RegionOptionIn) (out *dto.RegionOptionOut, err error)
		// OptionByDriver 司机区域选项
		//
		// 参数:
		//   - ctx: 上下文
		//   - in: 无
		//
		// 返回:
		//   - out.Option: 选项
		//   - err: 错误
		OptionByDriver(ctx context.Context, _ *dto.RegionOptionByDriverIn) (out *dto.RegionOptionByDriverOut, err error)
	}
)

var (
	localRegion IRegion
)

func Region() IRegion {
	if localRegion == nil {
		panic("implement not found for interface IRegion, forgot register?")
	}
	return localRegion
}

func RegisterRegion(i IRegion) {
	localRegion = i
}
