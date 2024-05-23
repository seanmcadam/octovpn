package main

import (
	"testing"

	"github.com/seanmcadam/octovpn/common/flags"
	"github.com/seanmcadam/octovpn/common/settings"
)

func TestCompile(t *testing.T) {}

func TestConfigFile(t *testing.T) {

	commandLineFlags = flags.ParseFlags()
	config, err := settings.ReadConfig(*commandLineFlags.ConfigFile)
	if err != nil {
		t.Errorf("Read Config: %s", err)
	}
	if err := config.Validate(); err != nil {
		t.Errorf("Configuration Validateion: %s", err)
	}
}
