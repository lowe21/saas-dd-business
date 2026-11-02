package tencent

type CommonResult struct {
	Status  int    `json:"status"`  // 状态码
	Message string `json:"message"` // 状态说明
	Result  any    `json:"result"`  // 结果
}

type (
	DirectionCyclingParams struct {
		From string `json:"from"` // 起点纬经度
		To   string `json:"to"`   // 终点纬经度
	}
	DirectionCyclingResult struct {
		Routes []struct {
			Distance float64   `json:"distance"` // 路线距离；单位：米
			Duration float64   `json:"duration"` // 路线时长；单位：分钟
			Polyline []float64 `json:"polyline"` // 线段
			Steps    []struct {
				Distance    float64 `json:"distance"`     // 路段距离；单位：米
				PolylineIdx []int   `json:"polyline_idx"` // 线段索引
			} `json:"steps"` // 路段
		} `json:"routes"` // 路线
	}
)

type (
	DirectionDrivingParams struct {
		From     string `json:"from"`      // 起点纬经度
		To       string `json:"to"`        // 终点纬经度
		Policy   string `json:"policy"`    // 策略
		GetSpeed int    `json:"get_speed"` // 是否返回速度；0=否，1=是
	}
	DirectionDrivingResult struct {
		Routes []struct {
			Distance float64   `json:"distance"` // 路线距离；单位：米
			Duration float64   `json:"duration"` // 路线时长；单位：分钟
			Polyline []float64 `json:"polyline"` // 线段
			Speed    []struct {
				Distance    float64 `json:"distance"`     // 路段距离；单位：米
				Speed       float64 `json:"speed"`        // 路段速度；单位：千米/时
				PolylineIdx []int   `json:"polyline_idx"` // 线段索引
			} `json:"speed"` // 路况
		} `json:"routes"`
	}
)

type (
	ParseCoordinatesParams struct {
		Location string `json:"location"` // 经纬度
	}
	ParseCoordinatesResult struct {
		Address            string `json:"address"` // 标准地址
		FormattedAddresses struct {
			Recommend string `json:"recommend"` // 推荐地址
		} `json:"formatted_addresses"` // 格式化地址
		AdInfo struct {
			Adcode string `json:"adcode"` // 行政区划编码
		}
	}
)
