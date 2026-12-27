package main

import (
	"crosshatch/internal/config"
	"crosshatch/internal/controllers"
	"crosshatch/internal/database"
	"crosshatch/internal/go2rtc"
	"crosshatch/internal/proxy"
	"crosshatch/internal/repositories"
	"crosshatch/internal/services"

	"github.com/bwees/gusset"
	"github.com/bwees/gusset/web"
)

const (
	Controller gusset.Layer = "controller"
	Service    gusset.Layer = "service"
	Repository gusset.Layer = "repository"
	Database   gusset.Layer = "database"
)

const defaultPort = 3000

var crosshatch = gusset.Module{
	Name: "crosshatch",
	Layers: gusset.Layers{
		Controller: {
			controllers.NewSignIn,
			controllers.NewAuthController,
			controllers.NewUsersController,
			controllers.NewPrinterController,
			controllers.NewFilamentController,
			controllers.NewNotificationController,
			controllers.NewLiveController,
			controllers.NewFrontendController,
			proxy.NewGo2RTCProxy,
		},
		Service: {
			services.NewAuthService,
			services.NewPrinterService,
			services.NewFilamentService,
			services.NewNotificationService,
		},
		Repository: {
			repositories.NewPrinterRepository,
			repositories.NewFilamentRepository,
			repositories.NewUserRepository,
			repositories.NewSessionRepository,
			repositories.NewNotificationRepository,
			repositories.NewAppConfigRepository,
			go2rtc.NewClient,
		},
		Database: {
			database.Open,
			database.OpenSQL,
			database.NewMigrator,
		},
	},
}

func New(c config.Config) gusset.App {
	c.Web.Port = defaultPort
	return gusset.App{
		Modules: []gusset.Module{crosshatch, web.Module(c.Web)},
		Rules: gusset.Rules{
			Controller: {Service},
			Service:    {Repository},
			Repository: {Database},
			Database:   {Database},
		},
	}
}

func main() { gusset.Main(New) }
