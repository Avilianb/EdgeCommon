package utils

import (
	"context"
	"net"
	"time"
)

func DigTraceIP(domain string) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, domain)
	if err != nil {
		return nil, err
	}

	result := []string{}
	seen := map[string]bool{}
	for _, addr := range addrs {
		ip := addr.IP.String()
		if len(ip) == 0 || seen[ip] {
			continue
		}
		seen[ip] = true
		result = append(result, ip)
	}
	return result, nil
}
