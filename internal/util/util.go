package util

func HasPort(addr string) bool {
	for i := len(addr) - 1; i >= 0; i-- {
		if addr[i] == ':' {
			return true
		}

		if addr[i] == ']' {
			return false
		}
	}

	return false
}

func DefaultPort(host string, port string) string {
	if HasPort(host) {
		return host
	}

	return host + ":" + port
}
