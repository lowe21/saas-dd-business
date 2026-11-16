package tencent

import (
	"context"
	"fmt"
	"math"
	"net/http"

	"github.com/gogf/gf/v2/net/gclient"
	"github.com/gogf/gf/v2/text/gregex"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/sdk/lbs"
)

type Tencent struct {
	options *Options
	client  *gclient.Client
}

func (t *Tencent) DirectionCycling(ctx context.Context, param *lbs.DirectionCyclingParam) (result *lbs.DirectionCyclingResult, err error) {
	rawResult := &DirectionCyclingResult{}

	if err = t.httpGet(ctx, "/ws/direction/v1/ebicycling", &DirectionCyclingParam{
		From: fmt.Sprintf("%.6f,%.6f", param.OriginLatitude, param.OriginLongitude),
		To:   fmt.Sprintf("%.6f,%.6f", param.DestinationLatitude, param.DestinationLongitude),
	}, rawResult); err != nil {
		return
	}

	result = &lbs.DirectionCyclingResult{
		Routes: make([]*lbs.DirectionCyclingRoute, 0, len(rawResult.Routes)),
	}

	for _, route := range rawResult.Routes {
		for i := 2; i < len(route.Polyline); i++ {
			route.Polyline[i] = route.Polyline[i-2] + route.Polyline[i]/1e6
		}

		steps := make([]*lbs.DirectionCyclingStep, 0, len(route.Steps))
		for _, step := range route.Steps {
			if len(step.PolylineIdx) < 2 {
				continue
			}
			start, end := step.PolylineIdx[0], step.PolylineIdx[1]
			if start < 0 || end < start || end >= len(route.Polyline) || start%2 != 0 || end%2 != 1 {
				continue
			}
			polyline := make([]*lbs.DirectionCyclingPoint, 0, (end-start+1)/2)
			for i := start; i < end; i += 2 {
				polyline = append(polyline, &lbs.DirectionCyclingPoint{
					Longitude: route.Polyline[i+1],
					Latitude:  route.Polyline[i],
				})
			}
			steps = append(steps, &lbs.DirectionCyclingStep{
				Distance: step.Distance,
				Polyline: polyline,
			})
		}

		result.Routes = append(result.Routes, &lbs.DirectionCyclingRoute{
			Distance: math.Ceil(float64(route.Distance)/100) / 10,
			Duration: route.Duration,
			Steps:    steps,
		})
	}

	return
}

func (t *Tencent) DirectionDriving(ctx context.Context, param *lbs.DirectionDrivingParam) (result *lbs.DirectionDrivingResult, err error) {
	rawResult := &DirectionDrivingResult{}

	policy := "TRIP"
	switch param.Policy {
	case constant.DirectionPolicyShortDistance:
		policy = "SHORT_DISTANCE"
	case constant.DirectionPolicyLeastDuration:
		policy = "LEAST_TIME"
	}

	if err = t.httpGet(ctx, "/ws/direction/v1/driving", &DirectionDrivingParam{
		From:     fmt.Sprintf("%.6f,%.6f", param.OriginLatitude, param.OriginLongitude),
		To:       fmt.Sprintf("%.6f,%.6f", param.DestinationLatitude, param.DestinationLongitude),
		Policy:   policy,
		GetSpeed: 1,
	}, rawResult); err != nil {
		return
	}

	result = &lbs.DirectionDrivingResult{
		Routes: make([]*lbs.DirectionDrivingRoute, 0, len(rawResult.Routes)),
	}

	for _, route := range rawResult.Routes {
		for i := 2; i < len(route.Polyline); i++ {
			route.Polyline[i] = route.Polyline[i-2] + route.Polyline[i]/1e6
		}

		steps := make([]*lbs.DirectionDrivingStep, 0, len(route.Speed))
		for _, item := range route.Speed {
			if len(item.PolylineIdx) < 2 {
				continue
			}
			start, end := item.PolylineIdx[0], item.PolylineIdx[1]
			if start < 0 || end < start || end >= len(route.Polyline) || start%2 != 0 || end%2 != 1 {
				continue
			}
			polyline := make([]*lbs.DirectionDrivingPoint, 0, (end-start+1)/2)
			for i := start; i < end; i += 2 {
				polyline = append(polyline, &lbs.DirectionDrivingPoint{
					Longitude: route.Polyline[i+1],
					Latitude:  route.Polyline[i],
				})
			}
			step := &lbs.DirectionDrivingStep{
				Distance: item.Distance,
				Polyline: polyline,
			}
			if item.Speed > 0 {
				step.Duration = int(math.Ceil(float64(item.Distance) / float64(item.Speed) * 3.6))
			}
			steps = append(steps, step)
		}

		result.Routes = append(result.Routes, &lbs.DirectionDrivingRoute{
			Distance: math.Ceil(float64(route.Distance)/100) / 10,
			Duration: route.Duration,
			Steps:    steps,
		})
	}

	return
}

func (t *Tencent) ParseCoordinates(ctx context.Context, param *lbs.ParseCoordinatesParam) (result *lbs.ParseCoordinatesResult, err error) {
	rawResult := &ParseCoordinatesResult{}

	if err = t.httpGet(ctx, "/ws/geocoder/v1", &ParseCoordinatesParam{
		Location: fmt.Sprintf("%.6f,%.6f", param.Latitude, param.Longitude),
	}, rawResult); err != nil {
		return
	}

	address := rawResult.Address
	if rawResult.FormattedAddresses.Recommend != "" {
		address = rawResult.FormattedAddresses.Recommend
	}

	return &lbs.ParseCoordinatesResult{
		AdCode:  rawResult.AdInfo.Adcode,
		Address: address,
	}, nil
}

func (t *Tencent) buildURL(path string) (url string) {
	if !gregex.IsMatchString(`^https?://`, path) {
		url = gstr.TrimRight(t.options.APIBaseURL, "/") + "/" + gstr.TrimLeft(path, "/")
	} else {
		url = path
	}

	delimiter := "?"
	if gstr.Contains(url, delimiter) {
		delimiter = "&"
	}

	return url + delimiter + "key=" + t.options.Key
}

func (t *Tencent) httpGet(ctx context.Context, path string, param, pointer any) (err error) {
	response, err := t.client.Get(ctx, t.buildURL(path), param)
	if err != nil {
		return
	}
	defer func() {
		_ = response.Close()
	}()

	if t.options.Debug {
		response.RawDump()
	}

	return t.parseResponse(response, pointer)
}

func (t *Tencent) parseResponse(response *gclient.Response, pointer any) (err error) {
	if response.StatusCode != http.StatusOK {
		return errcode.New(errcode.ErrGateway, fmt.Sprintf("HTTP %d %s", response.StatusCode, http.StatusText(response.StatusCode)))
	}

	result := &CommonResult{}
	if err = gconv.Scan(response.ReadAll(), result); err != nil {
		return
	}

	switch result.Status {
	case 0:
		if pointer != nil {
			err = gconv.Scan(result.Result, pointer)
		}
	default:
		err = errcode.ErrBusinessFailed
		if result.Message != "" {
			err = errcode.New(err, result.Message)
		}
	}

	return
}
