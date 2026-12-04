package hooks

import (
	dynatrace "github.com/Dynatrace/libbuildpack-dynatrace"
	"github.com/cloudfoundry/libbuildpack"
)

func init() {
	// enable monitoring for Node.JS, JVM, and the process itself
	libbuildpack.AddHook(dynatrace.NewHook("nodejs", "java", "process"))
}
