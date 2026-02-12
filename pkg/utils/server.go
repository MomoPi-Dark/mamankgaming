package utils

import (
	"fmt"
	"net"
	"strings"
)

func GetActualIP() string {
	addrs, err := net.InterfaceAddrs()

	if err != nil {
		fmt.Println("Error:", err)
		return ""
	}

	for _, addr := range addrs {
		if ipNet, ok := addr.(*net.IPNet); ok && !ipNet.IP.IsLoopback() {
			if ipNet.IP.To4() != nil {
				return ipNet.IP.String()
			}
		}
	}
	return "No external IP found"
}

func GetHost(host string) (string, error) {
	ipAddr, err := net.ResolveIPAddr("ip", host)
	if err != nil {
		return "", err
	}
	return ipAddr.String(), nil
}

func GetAddress(host string, port int) net.TCPAddr {
	if host == "" {
		host = "localhost"
	}
	if strings.Contains(host, ":") && !strings.HasPrefix(host, "[") {
		host = fmt.Sprintf("[%s]", host)
	}

	h, err := GetHost(host)

	var ip net.IP

	if err != nil {
		ip = net.ParseIP("[::]")
	} else {
		ip = net.ParseIP(h)
	}

	return net.TCPAddr{IP: ip, Port: port}
}

func GetFullAddress(host string, port int, secure *bool) string {
	h := "http"

	if secure != nil && *secure {
		h = "https"
	}

	addr := GetAddress(host, port)

	return fmt.Sprintf("%s://%s", h, addr.String())
}
