package events

import "crosshatch/internal/dtos"

// PrinterStatusChanged is an event. Previous is nil for the first status of a printer.
type PrinterStatusChanged struct {
	Serial   string
	Previous *dtos.PrinterStatus
	Status   dtos.PrinterStatus
}

// SendPush is a job: deliver one notification to one device of a user.
type SendPush struct {
	DeviceID      string
	UserID        string
	PrinterSerial string
	Title         string
	Body          string
}

// OrderKey keeps the notifications of a printer in order, because a new one replaces the last one on the device.
func (j SendPush) OrderKey() string { return j.DeviceID + ":" + j.PrinterSerial }
