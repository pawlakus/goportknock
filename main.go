package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"strconv"
	"time"
)

func main() {
	var tries int
	var timeout time.Duration
	var force4, force6 bool

	flag.IntVar(&tries, "tries", 2, "Number of retries per port")
	flag.DurationVar(&timeout, "timeout", 300*time.Millisecond, "Connection timeout")
	flag.BoolVar(&force4, "4", false, "Force IPv4 DNS resolution")
	flag.BoolVar(&force6, "6", false, "Force IPv6 DNS resolution")
	flag.Parse()

	if force4 && force6 {
		fmt.Fprintln(os.Stderr, "Error: cannot use both -4 and -6")
		os.Exit(1)
	}

	args := flag.Args()

	if tries < 1 || tries >= 6{
		fmt.Fprintln(os.Stderr, "Error: -tries must be in the 1-5 range. You asked for", tries)
		os.Exit(1)
	}

	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage:", os.Args[0], "-tries N -timeout D [-4|-6] host port1 [port2 ...]")
		os.Exit(1)
	} else if len(args) > 10 {
		fmt.Fprintln(os.Stderr, "Error: Too many arguments.")
		os.Exit(1)
	}

	host := args[0]
	portStrs := args[1:]

	ports := make([]int, len(portStrs))
	for i, p := range portStrs {
		val, err := strconv.Atoi(p)
		if err != nil || val < 1 || val > 65535 {
			fmt.Fprintln(os.Stderr, "Invalid port number:", p)
			os.Exit(1)
		}
		ports[i] = val
	}

	// Resolve IPs upfront based on host type and flags
	ips, err := resolveIPs(host, force4, force6)
	if err != nil {
		fmt.Fprintln(os.Stderr, "DNS resolution failed:", err)
		os.Exit(1)
	}

	if len(ips) == 0 {
		fmt.Fprintln(os.Stderr, "Error: no matching IP addresses found for the selected family")
		os.Exit(1)
	}

	dialer := net.Dialer{Timeout: timeout}

	// Knock ports in order, iterating through resolved IPs
	for _, port := range ports {
		for _, ip := range ips {
			addr := net.JoinHostPort(ip.String(), strconv.Itoa(port))
			for attempt := 1; attempt <= tries; attempt++ {
				fmt.Printf("Trying %s port %d (try %d/%d)", ip, port, attempt, tries)
				conn, err := dialer.Dial("tcp", addr)
				if err != nil {
					fmt.Println("  -> Failed:", err)
					continue
				}
				conn.Close()
				fmt.Println("  -> Success")
				break
			}
		}
	}
}

// resolveIPs handles FQDN resolution with family filtering, or returns direct IPs as-is.
func resolveIPs(host string, force4, force6 bool) ([]net.IP, error) {
	if ip := net.ParseIP(host); ip != nil {
        isV4 := ip.To4() != nil
        if force4 && !isV4 {
            fmt.Fprintln(os.Stderr, "Warning: provided IP is IPv6 but -4 was requested. Using", ip, "anyway.")
        } else if force6 && isV4 {
            fmt.Fprintln(os.Stderr, "Warning: provided IP is IPv4 but -6 was requested. Using", ip, "anyway.")
        }
		return []net.IP{ip}, nil
	}

	ips, err := net.LookupIP(host)
	if err != nil {
		return nil, err
	}

	var filtered []net.IP
	for _, ip := range ips {
		isV4 := ip.To4() != nil
		if force4 && !isV4 {
			continue
		}
		if force6 && isV4 {
			continue
		}
		filtered = append(filtered, ip)
	}
	return filtered, nil
}
