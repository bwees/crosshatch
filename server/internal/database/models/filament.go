package models

type Filament struct {
	TrayInfoIdx   string  `gorm:"primaryKey" json:"trayInfoIdx"`
	Brand         string  `gorm:"not null" json:"brand"`
	Name          string  `gorm:"not null" json:"name"`
	TrayType      string  `gorm:"not null" json:"trayType"`
	NozzleTempMin float64 `gorm:"not null" json:"nozzleTempMin"`
	NozzleTempMax float64 `gorm:"not null" json:"nozzleTempMax"`
}

func (Filament) TableName() string {
	return "filament"
}
