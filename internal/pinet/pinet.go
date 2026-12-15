// Package pinet builds the Podman network setting for Pi jurors and council
// members.
package pinet

import (
	"fmt"
	"net/url"
	"strings"
)

// IsolatedNetwork returns the Podman --network value that gives a container
// only the TCP ports of the listed endpoints, each of which must use host
// 127.0.0.1.  pasta forwards each port from the container's loopback to the
// host's loopback (-T).  Outbound sockets bound to 127.0.0.1 (-o) and no IPv6
// (-4) leave no other route.  With Podman 5.4.2 on 2026-12-15, a container
// with this setting reached the forwarded port and no other host loopback
// port, the host's own address, the LAN, DNS, or the internet.  pasta rejects
// -T together with --no-tcp.
func IsolatedNetwork(endpoints ...string) (string, error) {
	if len(endpoints) == 0 {
		return "", fmt.Errorf("isolated Pi network needs at least one endpoint")
	}
	options := []string{"pasta:-4", "-o", "127.0.0.1"}
	seen := map[string]bool{}
	for _, endpoint := range endpoints {
		parsed, err := url.Parse(endpoint)
		if err != nil {
			return "", fmt.Errorf("parse isolated Pi endpoint %q: %w", endpoint, err)
		}
		if parsed.Hostname() != "127.0.0.1" {
			return "", fmt.Errorf("isolated Pi endpoint %s must use host 127.0.0.1", endpoint)
		}
		port := parsed.Port()
		if port == "" {
			return "", fmt.Errorf("isolated Pi endpoint %s has no port", endpoint)
		}
		if !seen[port] {
			seen[port] = true
			options = append(options, "-T", port)
		}
	}
	return strings.Join(options, ","), nil
}
