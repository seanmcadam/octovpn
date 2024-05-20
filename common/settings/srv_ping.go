package settings

import (
	"fmt"

	"github.com/seanmcadam/loggy"
)

const PING_DEFAULT_FREQ_MS uint16 = 1000
const PING_MIN_FREQ_MS uint16 = 10
const PING_MAX_FREQ_MS uint16 = 15000
const PING_DEFAULT_TIMEOUT_MS uint16 = 1000
const PING_MIN_TIMEOUT_MS uint16 = 5
const PING_MAX_TIMEOUT_MS uint16 = 5000

type ConfigPingStruct struct {
	FrequencyMS *ConfigPingFreqType    `json:"frequencyms,omitempty"`
	TimeoutMS   *ConfigPingTimeoutType `json:"timeoutms,omitempty"`
	Inactive    *bool                  `json:"inactive,omitempty"`
}

func NewConfigPing(freq *ConfigPingFreqType, timeout *ConfigPingTimeoutType, inactive *bool) (config *ConfigPingStruct, err error) {

	config = &ConfigPingStruct{}

	if freq != nil && *freq != 0 {
		if err = freq.validate(); err != nil {
			return nil, err
		}
		config.FrequencyMS = freq
	} else {
		f := ConfigPingFreqType(PING_DEFAULT_FREQ_MS)
		config.FrequencyMS = &f
	}

	if timeout != nil && *timeout != 0 {
		if err = timeout.validate(); err != nil {
			return nil, err
		}
		config.TimeoutMS = timeout
	} else {
		t := ConfigPingTimeoutType(PING_DEFAULT_TIMEOUT_MS)
		config.TimeoutMS = &t
	}

	if inactive != nil && *inactive {
		config.Inactive = inactive
	}

	return config, err
}

func (p *ConfigPingStruct) validateFatal() {
	if err := p.Validate(); err != nil {
		loggy.FatalfStack("")
	}
}
func (p *ConfigPingStruct) Validate() (err error) {
	if p == nil {
		loggy.FatalStack("nil method ptr")
	}

	if p.Inactive != nil && *p.Inactive {
		return nil
	}

	if err = p.FrequencyMS.validate(); err != nil {
		return fmt.Errorf("ConfigRouterValidate: %s", err)
	}

	if err = p.TimeoutMS.validate(); err != nil {
		return fmt.Errorf("ConfigRouterValidate: %s", err)
	}

	return nil
}

func (p *ConfigPingStruct) Freq() (freq ConfigPingFreqType) {
	if p.FrequencyMS != nil && p.FrequencyMS.validate() == nil {
		return *p.FrequencyMS
	}
	return ConfigPingFreqType(PING_DEFAULT_FREQ_MS)
}
func (p *ConfigPingStruct) Timeout() (freq ConfigPingTimeoutType) {
	if p.TimeoutMS != nil && p.TimeoutMS.validate() == nil {
		return *p.TimeoutMS
	}
	return ConfigPingTimeoutType(PING_DEFAULT_TIMEOUT_MS)
}
