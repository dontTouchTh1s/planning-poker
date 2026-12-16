package platform

import "net"

// LocalIPs returns the non-loopback IPv4 addresses of this host.
func LocalIPs() []string {
	var ips []string
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return ips
	}
	for _, addr := range addrs {
		ipnet, ok := addr.(*net.IPNet)
		if !ok || ipnet.IP.IsLoopback() {
			continue
		}
		if ip4 := ipnet.IP.To4(); ip4 != nil {
			ips = append(ips, ip4.String())
		}
	}
	return ips
}

// ShareHosts returns local IPs ordered so private addresses come first.
func ShareHosts() []string {
	var private, other []string
	for _, entry := range LocalIPs() {
		ip := net.ParseIP(entry)
		if ip == nil || ip.IsLinkLocalUnicast() {
			continue
		}
		if ip.IsPrivate() {
			private = append(private, entry)
		} else {
			other = append(other, entry)
		}
	}
	return append(private, other...)
}
