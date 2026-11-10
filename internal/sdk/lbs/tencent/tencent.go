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

func (t *Tencent) DirectionCycling(ctx context.Context, req *lbs.DirectionCyclingReq) (res *lbs.DirectionCyclingRes, err error) {
	result := &DirectionCyclingResult{}

	if err = t.httpGet(ctx, "/ws/direction/v1/ebicycling", &DirectionCyclingParams{
		From: fmt.Sprintf("%.6f,%.6f", req.OriginLatitude, req.OriginLongitude),
		To:   fmt.Sprintf("%.6f,%.6f", req.DestinationLatitude, req.DestinationLongitude),
	}, result); err != nil {
		return
	}

	res = &lbs.DirectionCyclingRes{
		Routes: make([]*lbs.DirectionCyclingRoute, 0, len(result.Routes)),
	}

	for _, route := range result.Routes {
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

		res.Routes = append(res.Routes, &lbs.DirectionCyclingRoute{
			Distance: math.Ceil(float64(route.Distance)/100) / 10,
			Duration: route.Duration,
			Steps:    steps,
		})
	}

	return
}

func (t *Tencent) DirectionDriving(ctx context.Context, req *lbs.DirectionDrivingReq) (res *lbs.DirectionDrivingRes, err error) {
	result := &DirectionDrivingResult{}

	policy := "TRIP"
	switch req.Policy {
	case constant.DirectionPolicyShortDistance:
		policy = "SHORT_DISTANCE"
	case constant.DirectionPolicyLeastDuration:
		policy = "LEAST_TIME"
	}

	if err = t.httpGet(ctx, "/ws/direction/v1/driving", &DirectionDrivingParams{
		From:     fmt.Sprintf("%.6f,%.6f", req.OriginLatitude, req.OriginLongitude),
		To:       fmt.Sprintf("%.6f,%.6f", req.DestinationLatitude, req.DestinationLongitude),
		Policy:   policy,
		GetSpeed: 1,
	}, result); err != nil {
		return
	}

	res = &lbs.DirectionDrivingRes{
		Routes: make([]*lbs.DirectionDrivingRoute, 0, len(result.Routes)),
	}

	for _, route := range result.Routes {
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

		res.Routes = append(res.Routes, &lbs.DirectionDrivingRoute{
			Distance: math.Ceil(float64(route.Distance)/100) / 10,
			Duration: route.Duration,
			Steps:    steps,
		})
	}

	return
}

func (t *Tencent) ParseCoordinates(ctx context.Context, req *lbs.ParseCoordinatesReq) (res *lbs.ParseCoordinatesRes, err error) {
	result := &ParseCoordinatesResult{}

	if err = t.httpGet(ctx, "/ws/geocoder/v1", &ParseCoordinatesParams{
		Location: fmt.Sprintf("%.6f,%.6f", req.Latitude, req.Longitude),
	}, result); err != nil {
		return
	}

	address := result.Address
	if result.FormattedAddresses.Recommend != "" {
		address = result.FormattedAddresses.Recommend
	}

	return &lbs.ParseCoordinatesRes{
		AdCode:  result.AdInfo.Adcode,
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

func (t *Tencent) httpGet(ctx context.Context, path string, params, pointer any) (err error) {
	response, err := t.client.Get(ctx, t.buildURL(path), params)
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
