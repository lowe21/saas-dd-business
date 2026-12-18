package ip2region

import (
	"context"

	"github.com/lionsoul2014/ip2region/binding/golang/xdb"

	"github.com/gogf/gf/v2/text/gstr"
)

type IP2Region struct {
	ipv4Buffer []byte
	ipv6Buffer []byte
}

func (i *IP2Region) Search(_ context.Context, param *SearchParam) (result *SearchResult, err error) {
	defer func() {
		if err == nil && result == nil {
			result = &SearchResult{}
		}
	}()

	ip, err := xdb.ParseIP(param.IP)
	if err != nil {
		return
	}

	version, buffer := xdb.IPv4, i.ipv4Buffer
	if len(ip) == xdb.IPv6.Bytes {
		version, buffer = xdb.IPv6, i.ipv6Buffer
	}
	if len(buffer) == 0 {
		return
	}

	searcher, err := xdb.NewWithBuffer(version, buffer)
	if err != nil {
		return
	}

	data, err := searcher.Search(ip)
	if err != nil {
		return
	}
	if data == "" {
		return
	}

	parts := gstr.Split(data, "|")
	if len(parts) != 5 {
		return
	}
	for index, part := range parts {
		if part == "0" || part == "Reserved" {
			parts[index] = ""
		}
	}

	return &SearchResult{
		Country:  parts[0],
		Province: parts[1],
		City:     parts[2],
	}, nil
}
