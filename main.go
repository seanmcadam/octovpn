package main

import (
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/flags"
	"github.com/seanmcadam/octovpn/common/settings"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/internal/router"
)

var commandLineFlags *flags.CommandLineFlags

func main() {

	var (
		rtr interfaces.LayerInterface
		err error
	)

	//
	// Get all of the command line flags
	//
	commandLineFlags = flags.ParseFlags()

	//
	// Read Config
	//
	config, err := settings.ReadConfig(*commandLineFlags.ConfigFile)
	if err != nil {
		loggy.Fatalf("Read Config: %s", err)
	}

	//
	// Validates all of the configuration recursivly
	//
	if err := config.Validate(); err != nil {
		loggy.Fatalf("Configuration Validateion: %s", err)
	}

	cx := ctx.New()
	if rtr, err = router.New(cx, config); err != nil {
		loggy.Fatalf("Router Error: %s", err)
	}

	loggy.Debugf("%s Router Started", rtr.Id())

	<-rtr.DoneChan()

}
