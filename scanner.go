package main

import (
	"context"
	"fmt"
	"net"
	"os/exec"
	"runtime"
	"sync"
	"time"
)

// ports to try for TCP connect - include your messenger port (8888)
var portsToTry = []string{"22", "80", "443", "3389", "8888"}

func ScannerIp() {
	ip, ipnet, err := firstIPv4()
	if err != nil {
		fmt.Println("Couldn't find local IPv4 address:", err)
		return
	}
	network := ip.Mask(ipnet.Mask)
	fmt.Printf("Local IP: %s, network: %s\n", ip.String(), ipnet.String())

	// build start/end for /24 (safe default - if netmask smaller you'd need different logic)
	start := make(net.IP, len(network))
	copy(start, network)
	start[3]++ // first host

	end := make(net.IP, len(network))
	copy(end, network)
	end[3] = start[3] + 254 // last host for /24

	fmt.Println("Scanning hosts in /24 (this can take a few seconds)...")

	concurrency := 200
	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup
	var mu sync.Mutex
	live := map[string]bool{}

	for ip := start; !ipGreater(ip, end); incIP(ip) {
		ipStr := ip.String()
		wg.Add(1)
		sem <- struct{}{}
		go func(target string) {
			defer wg.Done()
			defer func() { <-sem }()

			// 1) Try TCP ports
			for _, p := range portsToTry {
				if tcpConnect(target, p, 300*time.Millisecond) {
					mu.Lock()
					live[target] = true
					mu.Unlock()
					return
				}
			}

			// 2) Optional: try system ping (slower but finds more hosts)
			if systemPing(target, 1, 800*time.Millisecond) {
				mu.Lock()
				live[target] = true
				mu.Unlock()
				return
			}
		}(ipStr)
	}

	wg.Wait()

	fmt.Println("Live hosts found:")
	for h := range live {
		fmt.Println(" -", h)
	}
}

// tcpConnect tries to TCP connect to target:port within timeout.
// Returns true if connect succeeded.
func tcpConnect(ip, port string, timeout time.Duration) bool {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	d := net.Dialer{}
	conn, err := d.DialContext(ctx, "tcp", net.JoinHostPort(ip, port))
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

// systemPing uses the OS ping command to check if host replies.
// count is number of pings to send. timeout is per ping timeout.
func systemPing(ip string, count int, timeout time.Duration) bool {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		// -n count, -w timeout(ms) per reply
		cmd = exec.Command("ping", "-n", fmt.Sprintf("%d", count), "-w", fmt.Sprintf("%d", timeout.Milliseconds()), ip)
	} else {
		// -c count, -W timeout(s) (Linux uses seconds), adjust to int seconds
		sec := int((timeout + time.Millisecond*999) / time.Second)
		cmd = exec.Command("ping", "-c", fmt.Sprintf("%d", count), "-W", fmt.Sprintf("%d", sec), ip)
	}
	// don't show output, just check exit code
	if err := cmd.Run(); err == nil {
		return true
	}
	return false
}

// firstIPv4 returns the first non-loopback IPv4 address and its net.IPNet
func firstIPv4() (net.IP, *net.IPNet, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, nil, err
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, a := range addrs {
			ip, ipnet, err := net.ParseCIDR(a.String())
			if err != nil || ip.To4() == nil {
				continue
			}
			return ip.To4(), ipnet, nil
		}
	}
	return nil, nil, fmt.Errorf("no suitable IPv4 address found")
}

// incIP increments IPv4 ip in-place
func incIP(ip net.IP) {
	for i := len(ip) - 1; i >= 0; i-- {
		ip[i]++
		if ip[i] != 0 {
			break
		}
	}
}

// ipGreater returns true if a > b
func ipGreater(a, b net.IP) bool {
	for i := 0; i < 4; i++ {
		if a[i] > b[i] {
			return true
		}
		if a[i] < b[i] {
			return false
		}
	}
	return false
}
