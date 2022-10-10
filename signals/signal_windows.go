// Copyright (c) citicbank.com All rights reserved
// +build windows

package signals

import (
	"os"
)

var shutdownSignals = []os.Signal{os.Interrupt}
