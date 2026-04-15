package main

import (
	"flag"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app"
	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
	"github.com/sohu-mptc/dpilot/server/pkg/utils/version/verflag"
	"k8s.io/klog/v2"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
)

var shutdownSignals = []os.Signal{os.Interrupt, syscall.SIGTERM}

// SetupSignalHandler registers for SIGINT and SIGTERM. It returns a channel that's
// closed on the first signal. A second signal will cause an immediate os.Exit(1).
// Callers should use the returned channel to stop long-running work gracefully.
func SetupSignalHandler() (stopCh <-chan struct{}) {
	stop := make(chan struct{})
	sig := make(chan os.Signal, 2)
	signal.Notify(sig, shutdownSignals...)
	go func() {
		// On first signal, close stop channel so callers can clean up.
		<-sig
		close(stop)
		// If a second signal is received, exit immediately.
		<-sig
		os.Exit(1)
	}()
	return stop
}

func main() {
	// Use number of CPUs for GOMAXPROCS so behavior is predictable in CI/containers.
	runtime.GOMAXPROCS(runtime.NumCPU())

	// Handle --version / --help flags from verflag and klog.
	verflag.PrintAndExitIfRequested()

	klog.InitFlags(nil)
	flag.Parse()

	// Load log configuration from environment variable or default path
	configuration.LoadLogConfig("")
	logf.SetLogger(klog.Background())
	klog.MaxSize = 64 * 1024 * 1024
	defer klog.Flush()

	stopCh := SetupSignalHandler()
	command := app.NewDPilotCommand(stopCh)
	if err := command.Execute(); err != nil {
		klog.Errorf("command execution failed: %v", err)
		os.Exit(1)
	}
}
