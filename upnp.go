package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"time"

	"github.com/huin/goupnp/dcps/internetgateway2"
)

type igdClient interface {
	AddPortMappingCtx(ctx context.Context, remoteHost string, extPort uint16, proto string, intPort uint16, intClient string, enabled bool, desc string, lease uint32) error
	DeletePortMappingCtx(ctx context.Context, remoteHost string, extPort uint16, proto string) error
	GetExternalIPAddressCtx(ctx context.Context) (string, error)
}

type gateway struct {
	igdClient
	location *url.URL
}

// findGateways asks the network for routers, newest protocol version first.
func findGateways(ctx context.Context) (found []gateway) {
	if cs, _, err := internetgateway2.NewWANIPConnection2ClientsCtx(ctx); err == nil {
		for _, c := range cs {
			found = append(found, gateway{c, c.Location})
		}
	}
	if cs, _, err := internetgateway2.NewWANIPConnection1ClientsCtx(ctx); err == nil {
		for _, c := range cs {
			found = append(found, gateway{c, c.Location})
		}
	}
	if cs, _, err := internetgateway2.NewWANPPPConnection1ClientsCtx(ctx); err == nil {
		for _, c := range cs {
			found = append(found, gateway{c, c.Location})
		}
	}
	return found
}

// upnpMap opens port on the router and returns the public address, the public
// port and a function that removes the mapping.
func upnpMap(port int) (string, int, func(), error) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	gateways := findGateways(ctx)
	if len(gateways) == 0 {
		return "", 0, nil, errors.New("router does not support UPnP (or it is turned off)")
	}

	var lastErr error
	for _, c := range gateways {
		local, err := localIPToward(c.location.Hostname())
		if err != nil {
			lastErr = err
			continue
		}
		ext, err := c.GetExternalIPAddressCtx(ctx)
		if err != nil {
			lastErr = err
			continue
		}
		eip := net.ParseIP(ext)
		if eip == nil || eip.IsPrivate() || isCGNAT(eip) {
			lastErr = fmt.Errorf("router's internet address %s is not public (carrier-grade NAT); internet relay not possible", ext)
			continue
		}
		for _, extPort := range []int{port, port + 1, port + 2} {
			okUDP := c.AddPortMappingCtx(ctx, "", uint16(extPort), "UDP", uint16(port), local, true, "iOS Screen Share TURN", 0) == nil
			okTCP := c.AddPortMappingCtx(ctx, "", uint16(extPort), "TCP", uint16(port), local, true, "iOS Screen Share TURN", 0) == nil
			if okUDP || okTCP {
				unmap := func() {
					dctx, dc := context.WithTimeout(context.Background(), 3*time.Second)
					defer dc()
					_ = c.DeletePortMappingCtx(dctx, "", uint16(extPort), "UDP")
					_ = c.DeletePortMappingCtx(dctx, "", uint16(extPort), "TCP")
				}
				return ext, extPort, unmap, nil
			}
		}
		lastErr = errors.New("router refused the port mapping")
	}
	return "", 0, nil, lastErr
}
