/*
Copyright 2014 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Package verflag defines utility functions to handle command line flags
// related to version of Kubernetes.
package verflag

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/sohu-mptc/dpilot/server/pkg/utils/version"

	flag "github.com/spf13/pflag"
)

type versionValue int

const (
	VersionFalse versionValue = 0
	VersionTrue  versionValue = 1
	VersionRaw   versionValue = 2
)

const strRawVersion string = "raw"

func (v *versionValue) IsBoolFlag() bool {
	return true
}

func (v *versionValue) Get() interface{} {
	return versionValue(*v)
}

func (v *versionValue) Set(s string) error {
	if s == strRawVersion {
		*v = VersionRaw
		return nil
	}
	boolVal, err := strconv.ParseBool(s)
	if boolVal {
		*v = VersionTrue
	} else {
		*v = VersionFalse
	}
	return err
}

func (v *versionValue) String() string {
	if *v == VersionRaw {
		return strRawVersion
	}
	return fmt.Sprintf("%v", bool(*v == VersionTrue))
}

// The type of the flag as required by the pflag.Value interface
func (v *versionValue) Type() string {
	return "version"
}

func VersionVar(p *versionValue, name string, value versionValue, usage string) {
	*p = value
	flag.Var(p, name, usage)
	// "--version" will be treated as "--version=true"
	flag.Lookup(name).NoOptDefVal = "true"
}

func Version(name string, value versionValue, usage string) *versionValue {
	p := new(versionValue)
	VersionVar(p, name, value, usage)
	return p
}

const versionFlagName = "version"
const buildInfoFlagName = "buildinfo"

var (
	versionFlag = Version(versionFlagName, VersionFalse, "Print version information and quit")
)

// AddFlags registers this package's flags on arbitrary FlagSets, such that they point to the
// same value as the global flags.
func AddFlags(fs *flag.FlagSet) {
	fs.AddFlag(flag.Lookup(versionFlagName))
}

// PrintAndExitIfRequested will check if the -version flag was passed
// and, if so, print the version and exit.
func PrintAndExitIfRequested() {
	found := false
	for _, arg := range os.Args {
		if strings.HasSuffix(arg, versionFlagName) || strings.HasSuffix(arg, buildInfoFlagName) {
			found = true
			break
		}
	}
	if !found {
		return
	}

	// Basic binary info
	binName := version.GetBinName()
	binVersion := version.GetBinVersion()
	// If binVersion is empty or default, try env fallback
	if binVersion == "" || binVersion == "000000" {
		if v := os.Getenv("BIN_VERSION"); v != "" {
			binVersion = v
		}
	}
	if binName == "" {
		if v := os.Getenv("BIN_NAME"); v != "" {
			binName = v
		}
	}
	fmt.Printf("BinaryName: %s\n", binName)

	// Build timestamp: try to parse RFC3339 and format as YYYYMMDDhhmmss (e.g. 20251229155230)
	buildDate := version.GetBuildDate()
	// fallback to env
	if buildDate == "1970-01-01T00:00:00Z" || buildDate == "" {
		if v := os.Getenv("BUILD_DATE"); v != "" {
			buildDate = v
		}
	}
	buildTimestamp := buildDate
	if t, err := time.Parse(time.RFC3339, buildDate); err == nil {
		buildTimestamp = t.UTC().Format("20060102150405")
	} else if t2, err2 := time.Parse("20060102150405", buildDate); err2 == nil {
		// already in desired format
		buildTimestamp = t2.Format("20060102150405")
	}
	fmt.Printf("BuildTime: %s\n", buildTimestamp)

	// Git branch + commit: prefer dedicated getter
	gitBranch := version.GetGitBranch()
	gitCommit := version.GetGitCommit()
	// fallbacks if compiled placeholders remain
	if gitBranch == "" {
		if v := os.Getenv("GIT_BRANCH"); v != "" {
			gitBranch = v
		}
	}
	if gitCommit == "" || strings.Contains(gitCommit, "$Format") || gitCommit == "$Format:%H$" {
		if v := os.Getenv("GIT_COMMIT"); v != "" {
			gitCommit = v
		}
	}
	// ensure short hash
	if len(gitCommit) > 7 {
		gitCommit = gitCommit[:7]
	}
	fmt.Printf("GitBranch: %s\n", gitBranch)
	fmt.Printf("GitCommit: %s\n", gitCommit)

	os.Exit(0)
}
