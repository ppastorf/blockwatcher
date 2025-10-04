package protocol

// Supported protocols for RPC endpoints
var supportedProtocols = map[string]bool{
	"http":  true,
	"https": true,
	"ws":    true,
	"wss":   true,
}

// IsSupportedProtocol checks if the protocol is supported
func IsSupportedProtocol(protocol string) bool {
	return supportedProtocols[protocol]
}

// GetSupportedProtocols returns a list of supported protocols
func GetSupportedProtocols() []string {
	protocols := make([]string, 0, len(supportedProtocols))
	for protocol := range supportedProtocols {
		protocols = append(protocols, protocol)
	}
	return protocols
}
