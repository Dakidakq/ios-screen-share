package main

import (
	"fmt"
	"net"
	"sort"
	"strings"
)

type ifaceIP struct {
	iface string
	ip    net.IP
}

func localIPv4s() []ifaceIP {
	var out []ifaceIP
	ifs, _ := net.Interfaces()
	for _, ifc := range ifs {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		lname := strings.ToLower(ifc.Name)
		if strings.Contains(lname, "vethernet") || strings.Contains(lname, "virtualbox") || strings.Contains(lname, "vmware") || isVirtualMAC(ifc.HardwareAddr) {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, ad := range addrs {
			ipn, ok := ad.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := ipn.IP.To4()
			if ip4 == nil || ip4.IsLinkLocalUnicast() {
				continue
			}
			out = append(out, ifaceIP{iface: ifc.Name, ip: ip4})
		}
	}
	// Most direct link first: iPhone hotspot (USB), then this PC's own
	// Windows Mobile Hotspot (works on networks with client isolation).
	sort.SliceStable(out, func(i, j int) bool { return linkRank(out[i].ip) < linkRank(out[j].ip) })
	return out
}

// isVirtualMAC skips VM host adapters (VirtualBox, VMware, Hyper-V, WSL) that
// an iPhone can never reach.
func isVirtualMAC(mac net.HardwareAddr) bool {
	if len(mac) < 3 {
		return false
	}
	p := fmt.Sprintf("%02x:%02x:%02x", mac[0], mac[1], mac[2])
	switch p {
	case "0a:00:27", "08:00:27", "00:50:56", "00:0c:29", "00:05:69", "00:1c:14", "00:15:5d":
		return true
	}
	return false
}

func linkRank(ip net.IP) int {
	switch {
	case isIPhoneHotspot(ip):
		return 0
	case isWindowsHotspot(ip):
		return 1
	}
	return 2
}

// Windows Mobile Hotspot always uses 192.168.137.1/24 on the PC side.
func isWindowsHotspot(ip net.IP) bool {
	return inCIDR("192.168.137.0/24", ip)
}

// iPhone Personal Hotspot (USB, Wi-Fi or Bluetooth) always uses 172.20.10.0/28.
func isIPhoneHotspot(ip net.IP) bool {
	return inCIDR("172.20.10.0/28", ip)
}

func isCGNAT(ip net.IP) bool {
	return inCIDR("100.64.0.0/10", ip)
}

func inCIDR(cidr string, ip net.IP) bool {
	_, n, _ := net.ParseCIDR(cidr)
	return n.Contains(ip)
}

// isOwnIP reports whether ip belongs to this PC.
func isOwnIP(ip net.IP) bool {
	if ip.IsLoopback() {
		return true
	}
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.Equal(ip) {
			return true
		}
	}
	return false
}

func localIPToward(host string) (string, error) {
	c, err := net.Dial("udp4", net.JoinHostPort(host, "1900"))
	if err != nil {
		return "", err
	}
	defer c.Close()
	return c.LocalAddr().(*net.UDPAddr).IP.String(), nil
}
