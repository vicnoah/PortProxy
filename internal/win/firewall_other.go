//go:build !windows

package win

func AllowInboundTCP(string, int) error { return ErrUnsupported }

func RemoveInboundTCP(string) error { return ErrUnsupported }
