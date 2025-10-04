package protocol

import (
	"fmt"
	"net/url"
	"strings"
)

// extractProtocolFromURL extracts the protocol from an RPC URL
func ExtractProtocolFromURL(rpcURL string) (string, error) {
	parsedURL, err := url.Parse(rpcURL)
	if err != nil {
		return "", fmt.Errorf("invalid RPC URL: %v", err)
	}

	protocol := strings.ToLower(parsedURL.Scheme)
	if protocol == "" {
		return "", fmt.Errorf("missing protocol in RPC URL: %s", rpcURL)
	}

	if !IsSupportedProtocol(protocol) {
		return "", fmt.Errorf(
			"unsupported protocol '%s'. Supported protocols: %v",
			protocol, GetSupportedProtocols())
	}

	return protocol, nil
}
