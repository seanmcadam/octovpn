package settings

import (
	"encoding/json"
	"testing"

	"github.com/seanmcadam/loggy"
)

func TestExample(t *testing.T) {
	loggy.Debugf("%s", Example())
}
func TestValidate(t *testing.T) {
	var err error

	config := &ConfigRouterStruct{}

	if err = json.Unmarshal([]byte(Example()), config); err != nil {
		t.Errorf("Unmarshal Err:%s", err)
	}

	if err = config.Validate(); err != nil {
		t.Errorf("Validation Err:%s", err)
	}
}
