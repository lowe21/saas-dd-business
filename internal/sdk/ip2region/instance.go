package ip2region

import (
	"context"
	"sync"

	"github.com/lionsoul2014/ip2region/binding/golang/xdb"
)

var (
	ip2Region *IP2Region
	mutex     sync.Mutex
)

func instance() *IP2Region {
	mutex.Lock()
	defer mutex.Unlock()

	if ip2Region == nil {
		options := newOptions()
		ipv4Buffer, err := xdb.LoadContentFromFile(options.IPv4DBPath)
		if err != nil {
			panic(err)
		}
		ipv6Buffer, err := xdb.LoadContentFromFile(options.IPv6DBPath)
		if err != nil {
			panic(err)
		}
		ip2Region = &IP2Region{
			ipv4Buffer: ipv4Buffer,
			ipv6Buffer: ipv6Buffer,
		}
	}

	return ip2Region
}

func Search(ctx context.Context, param *SearchParam) (*SearchResult, error) {
	return instance().Search(ctx, param)
}
