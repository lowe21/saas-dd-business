package ip2region

import (
	"github.com/gogf/gf/v2/frame/g"
)

const (
	ipv4DBPath = "data/ip2region_v4.xdb"
	ipv6DBPath = "data/ip2region_v6.xdb"
)

type Options struct {
	IPv4DBPath string
	IPv6DBPath string
}

func newOptions() *Options {
	options := &Options{}
	if err := g.Config().MustGet(nil, "ip2region").Scan(options); err != nil {
		panic(err)
	}
	if options.IPv4DBPath == "" {
		options.IPv4DBPath = ipv4DBPath
	}
	if options.IPv6DBPath == "" {
		options.IPv6DBPath = ipv6DBPath
	}

	return options
}
