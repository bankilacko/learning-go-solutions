package readsecretregister

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// parseChannelControlRegister constructs 4 octets (8-bit long uint) based on the parameter register.
func parseChannelControlRegister(charCtrl uint32) (uint8, uint8, uint8, uint8) {
	return uint8(charCtrl),
		uint8(charCtrl >> 8),
		uint8(charCtrl >> 24),
		uint8(charCtrl >> 16)
}
