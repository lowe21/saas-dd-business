package driver

import (
	"context"
	"sort"
	"sync"

	"golang.org/x/sync/errgroup"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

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
func (d *Driver) AvailableList(ctx context.Context, in *dto.DriverAvailableListIn) (out *dto.DriverAvailableListOut, err error) {
	geoSearchIdleDriverOut, err := service.Geo().SearchIdleDriver(ctx, &dto.GeoSearchIdleDriverIn{
		RegionID:  in.RegionID,
		Longitude: in.Longitude,
		Latitude:  in.Latitude,
		Radius:    constant.GeoIdleDriverRadius,
	})
	if err != nil {
		return
	}

	list := make([]*dto.DriverAvailableItem, 0, len(geoSearchIdleDriverOut.List))
	mutex := &sync.Mutex{}
	eg := &errgroup.Group{}
	eg.SetLimit(10)
	for _, item := range geoSearchIdleDriverOut.List {
		eg.Go(func() (err error) {
			driverAvailableInfoOut, err := service.Driver().AvailableInfo(ctx, &dto.DriverAvailableInfoIn{
				DriverID: item.DriverID,
				RegionID: in.RegionID,
			})
			if err != nil {
				return
			}
			if driverAvailableInfoOut.Status {
				mutex.Lock()
				defer mutex.Unlock()

				list = append(list, &dto.DriverAvailableItem{
					DriverID: item.DriverID,
					Name:     driverAvailableInfoOut.Name,
					Rate:     driverAvailableInfoOut.Rate,
					Distance: item.Distance,
					Version:  driverAvailableInfoOut.Version,
				})
			}
			return
		})
	}
	if err = eg.Wait(); err != nil {
		return
	}

	sort.Slice(list, func(i, j int) bool {
		if list[i].Rate != list[j].Rate {
			return list[i].Rate > list[j].Rate
		}
		if list[i].Distance != list[j].Distance {
			return list[i].Distance < list[j].Distance
		}
		return list[i].DriverID < list[j].DriverID
	})

	return &dto.DriverAvailableListOut{
		List: list,
	}, nil
}
