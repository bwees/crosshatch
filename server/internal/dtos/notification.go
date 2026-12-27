package dtos

// NotificationEvent identifies a printer status change worth notifying about.
type NotificationEvent string

const (
	EventComplete NotificationEvent = "complete"
	EventError    NotificationEvent = "error"
)

type VapidDto struct {
	PublicKey string `json:"publicKey"`
}

type PushSubscriptionDto struct {
	DeviceId string `json:"deviceId" minLength:"1"`
	Endpoint string `json:"endpoint" minLength:"1"`
	P256dh   string `json:"p256dh" minLength:"1"`
	Auth     string `json:"auth" minLength:"1"`
	User     UserDto
}

type UnsubscribeDto struct {
	DeviceId string `json:"deviceId" minLength:"1"`
}

type TestNotificationDto struct {
	DeviceId string `json:"deviceId" minLength:"1"`
	Serial   string `json:"serial" minLength:"1"`
}

type NotificationSettingsDto struct {
	Enabled        bool `json:"enabled"`
	NotifyComplete bool `json:"notifyComplete"`
	NotifyError    bool `json:"notifyError"`
}

type NotificationSettingsPathDto struct {
	DeviceId string `path:"deviceId"`
	Serial   string `path:"serial"`
}

type UpdateNotificationSettingsDto struct {
	NotificationSettingsPathDto
	NotificationSettingsDto
	User UserDto
}
