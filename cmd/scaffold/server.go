/*
Copyright 2022 The efucloud.com Authors.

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

package scaffold

import (
	"fmt"
	"github.com/efucloud/mock-runner/cmd/scaffold/options"
	"github.com/efucloud/mock-runner/pkg/mock"
	"github.com/spf13/cobra"
)

func NewScaffoldCommand() *cobra.Command {
	s := options.NewScaffoldOptions()
	cmd := &cobra.Command{
		Use: "create",
		Long: `mock project scaffold
mock-runner create ${project}
`,
		Short:        "mock-runner create",
		Example:      "mock-runner create mock-project",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return fmt.Errorf("you must specify a project name")
			}
			s.Project = args[0]
			cmd.SilenceUsage = true
			cmd.SilenceErrors = true
			return run(s)
		},
	}
	return cmd
}
func run(o *options.ScaffoldOptions) (err error) {
	mock.Scaffold(o.Project)
	return nil
}
