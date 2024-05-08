package settings

import (
	"encoding/json"
	"io"
	"os"

	"github.com/seanmcadam/loggy"
)

func ReadConfig(filepath string) (config *ConfigRouterStruct, err error) {
	// Open the JSON file

	file, err := os.Open(filepath)
	if err != nil {
		return nil, loggy.Errf("READ ERROR: opening file: %s", err)
	}
	defer file.Close()

	rawFileByteValue, err := io.ReadAll(file)
	if err != nil {
		return nil, loggy.Errf("READ ERROR: reading file: %s", err)
	}

	Config := &ConfigRouterStruct{}

	if err = json.Unmarshal(rawFileByteValue, Config); err != nil {
		return nil, loggy.Errf("READ ERROR: marshaling JSON: %s", err)
	}

	if err = Config.Validate(); err != nil {
		return nil, err
	}

	return Config, nil
}
