// work in progress - this will actually provide a better experience for users that prefer not having any sort of colours
// Also, I will try to make this customizable as possible.

package preferences

import (
	"os"

	"github.com/spf13/viper"
)

type Preferences struct {
	Theme       string `mapstructure:"theme"`
	Quiet       bool   `mapstructure:"quiet"`
	AutoConfirm bool   `mapstructure:"auto_confirm"`
}

func Load() Preferences {
	var preferences Preferences
	viper.UnmarshalKey("preferences", &preferences)

	if os.Getenv("NO_COLOR") != "" {
		preferences.Theme = "mono"
	}

	return preferences
}
