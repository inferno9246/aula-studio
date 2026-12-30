package aula

// Transport abstracts Linux USB/HID communication with the keyboard.
type Transport interface {
	// SetFeatureReport sends a 64-byte HID feature report on interface 3.
	SetFeatureReport(data [reportSize]byte) error

	// GetFeatureReport reads a 64-byte HID feature report from interface 3.
	GetFeatureReport() ([reportSize]byte, error)

	// InitLCD prepares the LCD data interface (interface 2) for transfers.
	// This is called lazily before the first LCD data page is sent.
	InitLCD() error

	// WriteLCDPage sends a 4096-byte data page via the LCD data interface.
	WriteLCDPage(data []byte) error

	// ReadLCDAck reads a 64-byte acknowledgment from the LCD data interface
	// with a timeout.
	ReadLCDAck() ([]byte, error)

	// Close releases all USB/HID resources.
	Close()
}
