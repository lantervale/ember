package ember

import (
	"github.com/lantervale/ember/platform/ios"
	"github.com/lantervale/ember/world"
)

// runnerPlugin runs the World on the app's screen; what stops it goes to the system's
// log, which keeps an app's crashes itself.
func runnerPlugin(string) world.Plugin { return ios.Plugin{} }
