package flags

import (
	"flag"

	"github.com/seanmcadam/loggy"
)

type CommandLineFlags struct {
	Debug      *DebugFlags
	ConfigFile *string
}

func ParseFlags() (clf *CommandLineFlags) {
	var d DebugFlags
	var c string = ""

	clf = &CommandLineFlags{
		Debug:      &d,
		ConfigFile: &c,
	}

	flag.StringVar(clf.ConfigFile, "config", "./config.json", "Configuration file, JSON")
	flag.Parse()

	if *clf.ConfigFile == "" {
		loggy.Fatalf("No Configuration File Specified")
	}

	return clf
}
