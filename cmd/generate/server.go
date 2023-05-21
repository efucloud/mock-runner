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

package generate

import (
	"github.com/efucloud/mock-runner/cmd/generate/options"
	"github.com/efucloud/mock-runner/pkg/mock"
	"github.com/spf13/cobra"
)

func NewGenerateCommand() *cobra.Command {
	s := options.NewScaffoldOptions()
	cmd := &cobra.Command{
		Use:          "generate",
		Short:        "generate mock-runner project by swagger json",
		Example:      "mock-runner generate -p=mock-project -f=./swagger.json",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			cmd.SilenceErrors = true
			return run(s)
		},
	}
	flags := cmd.Flags()
	flags.StringVarP(&s.Project, "project", "p", "", "project name")
	flags.StringVarP(&s.File, "file", "f", "", "swagger json file path")

	return cmd
}
func run(o *options.GenerateOptions) (err error) {
	mock.Generate(o.Project, o.File)
	return nil
}
