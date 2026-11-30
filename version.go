package smpp

// Version is an SMPP protocol version.
type Version uint8

const (
	// V34 - SMPP version 3.4.
	V34 Version = 0x34
	// V50 - SMPP version 5.0.
	V50 Version = 0x50
)

// Uint8 returns the version as the one-octet interface_version value.
func (v Version) Uint8() uint8 {
	return uint8(v)
}

// SupportsCommand reports whether the version implements the command.
func (v Version) SupportsCommand(commandID uint32) bool {
	switch v {
	case V34:
		return supportedCommandsV34[commandID]
	case V50:
		return supportedCommandsV50[commandID]
	}

	return false
}
