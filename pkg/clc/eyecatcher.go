package clc

import "bytes"

// SMC-R and SMC-D eyecatchers
var (
	SMCREyecatcher = []byte{0xE2, 0xD4, 0xC3, 0xD9}
	SMCDEyecatcher = []byte{0xE2, 0xD4, 0xC3, 0xC4}
)

const (
	// EyecatcherLen is the length of an eyecatcher
	EyecatcherLen = 4
)

// Eyecatcher stores a SMC Eyecatcher
type Eyecatcher [EyecatcherLen]byte

// String converts the eyecatcher to a string
func (e Eyecatcher) String() string {
	if bytes.Equal(e[:], SMCREyecatcher) {
		return "SMC-R"
	}
	if bytes.Equal(e[:], SMCDEyecatcher) {
		return "SMC-D"
	}
	return "Unknown"
}

// HasEyecatcher checks if there is a SMC-R or SMC-D eyecatcher in buf
func HasEyecatcher(buf []byte) bool {
	if bytes.Equal(buf[:EyecatcherLen], SMCREyecatcher) {
		return true
	}
	if bytes.Equal(buf[:EyecatcherLen], SMCDEyecatcher) {
		return true
	}
	return false
}
