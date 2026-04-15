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

package version

func GetBinName() string {
	return binName
}

func GetBinVersion() string {
	return binVersion
}

func GetGitBranch() string {
	return gitBranch
}

// GetGitCommit returns the git commit hash. If it's longer than 7 characters,
// it returns the short 7-character prefix to be concise.
func GetGitCommit() string {
	if len(gitCommit) > 7 {
		return gitCommit[:7]
	}
	return gitCommit
}

func GetBuildDate() string {
	return buildDate
}
