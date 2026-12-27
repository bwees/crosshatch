package config

import (
	"net/url"

	"github.com/bwees/gusset"
	"github.com/bwees/gusset/web"
)

type Config struct {
	Web           web.Config `envPrefix:"WEB_"`
	WebStaticPath string     `env:"WEB_STATIC_PATH"`
	DataDir       string     `env:"DATA_DIR" envDefault:"."`
	Go2RTC        Go2RTC     `envPrefix:"GO2RTC_"`
	Vapid         Vapid      `envPrefix:"VAPID_"`
}

type Go2RTC struct {
	WSURL  url.URL `env:"WS_URL" envDefault:"ws://localhost:1984"`
	APIURL url.URL `env:"API_URL" envDefault:"http://localhost:1984"`
}

// Vapid has the web-push keys. When either key is empty, both are loaded from,
// or generated and persisted to, the database.
type Vapid struct {
	Subject    string        `env:"SUBJECT" envDefault:"crosshatch@bwees.io"`
	PublicKey  string        `env:"PUBLIC_KEY"`
	PrivateKey gusset.Secret `env:"PRIVATE_KEY"`
}
