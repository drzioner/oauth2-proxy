// Command healthcheck probes oauth2-proxy's ping endpoint. The distroless image has no shell or curl.
package main

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	defaultPort     = "4180"
	defaultPingPath = "/ping"
	timeout         = 5 * time.Second
)

func extractPort(httpAddress string) string {
	addr := strings.TrimSpace(httpAddress)
	addr = strings.TrimPrefix(addr, "http://")
	addr = strings.TrimPrefix(addr, "https://")
	if addr == "" {
		return defaultPort
	}
	if _, port, err := net.SplitHostPort(addr); err == nil && port != "" {
		return port
	}
	return defaultPort
}

func healthURL(httpAddress, pingPath string) string {
	port := extractPort(httpAddress)
	path := strings.TrimSpace(pingPath)
	if path == "" {
		path = defaultPingPath
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return "http://127.0.0.1:" + port + path
}

func check(url string) error {
	client := http.Client{Timeout: timeout}
	response, err := client.Get(url)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("unexpected status %d", response.StatusCode)
	}
	return nil
}

func main() {
	url := healthURL(os.Getenv("OAUTH2_PROXY_HTTP_ADDRESS"), os.Getenv("OAUTH2_PROXY_PING_PATH"))
	if err := check(url); err != nil {
		fmt.Fprintln(os.Stderr, "healthcheck:", err)
		os.Exit(1)
	}
}
