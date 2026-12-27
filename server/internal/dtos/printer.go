package dtos

type Fan string

const (
	FanPart    Fan = "part"
	FanAux     Fan = "aux"
	FanChamber Fan = "chamber"
)

func (Fan) Values() []Fan { return []Fan{FanPart, FanAux, FanChamber} }

type PrinterPathDto struct {
	Serial string `path:"serial"`
}

type AMSPathDto struct {
	PrinterPathDto
	AmsID int `path:"amsId"`
}

type CreatePrinterDto struct {
	Serial     string `json:"serial" minLength:"1"`
	Name       string `json:"name" minLength:"1"`
	HostIP     string `json:"hostIp" minLength:"1"`
	AccessCode string `json:"accessCode" minLength:"1"`
}

type UpdatePrinterDto struct {
	PrinterPathDto
	Name       *string `json:"name,omitempty"`
	HostIP     *string `json:"hostIp,omitempty"`
	AccessCode *string `json:"accessCode,omitempty"`
}

type SetLightDto struct {
	PrinterPathDto
	State bool `json:"state"`
}

type SetPrintSpeedDto struct {
	PrinterPathDto
	Level int `json:"level" minimum:"1"`
}

type SetFanDto struct {
	PrinterPathDto
	Fan   Fan `json:"fan"`
	Speed int `json:"speed"`
}

type StartDryingDto struct {
	AMSPathDto
	Temperature int    `json:"temperature" minimum:"1"`
	Duration    int    `json:"duration" minimum:"1"`
	CoolingTemp int    `json:"coolingTemp"`
	Filament    string `json:"filament,omitzero"`
	RotateTray  bool   `json:"rotateTray,omitzero"`
}

type SetFilamentDto struct {
	PrinterPathDto
	AmsID         int    `json:"amsId"`
	TrayID        int    `json:"trayId"`
	TrayInfoIdx   string `json:"trayInfoIdx" minLength:"1"`
	TrayColor     string `json:"trayColor" minLength:"1"`
	TrayType      string `json:"trayType" minLength:"1"`
	NozzleTempMin int    `json:"nozzleTempMin" minimum:"1"`
	NozzleTempMax int    `json:"nozzleTempMax" minimum:"1"`
}

type PrinterStatusEventDto struct {
	Serial string `json:"serial"`
	PrinterStatus
}
