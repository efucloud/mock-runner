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

package server

import (
	"github.com/efucloud/common/signals"
	"github.com/efucloud/mock-runner/cmd/server/options"
	"github.com/efucloud/mock-runner/pkg/mock"
	"github.com/spf13/cobra"
	"os"
)

func NewRunnerServerCommand() *cobra.Command {
	s := options.NewServerRunOptions()
	cmd := &cobra.Command{
		Use:   "server",
		Short: "start mock-runner server",
		Example: `mock-runner server
metrics url is :metrics-port/metrics
swagger url is :metrics-port/swagger
swagger json request url is :metrics-port+1/apidocs.json
`,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			cmd.SilenceErrors = true
			return run(s, signals.SetupSignalHandler())
		},
	}
	flags := cmd.Flags()
	flags.StringVarP(&s.Path, "path", "p", "", "mock repo path")
	flags.StringVarP(&s.CreativeCloudAddress, "address", "d", "", "creative cloud address")
	flags.StringVarP(&s.User, "user", "u", "", "developer name")
	flags.BoolVarP(&s.Watch, "watch", "w", true, "watch path, if path's files changed will restart mock server to reload data")
	flags.IntVarP(&s.Port, "port", "a", 9000, "admin port, http port is metrics port+1, grpc port is metrics port+2")
	return cmd
}
func run(o *options.ServerRunOptions, stopCh <-chan struct{}) error {
	if len(o.CreativeCloudAddress) == 0 {
		o.CreativeCloudAddress = os.Getenv("EFUCLOUD_CREATIVE_CLOUD_ADDRESS")
	}
	if len(o.User) == 0 {
		o.User = os.Getenv("EFUCLOUD_USER")
	}
	//todo  校验是否为企业版或者机器在白名单中
	server := mock.NewServer(o.Path, o.Port, o.Watch)
	server.Start(stopCh)
	return nil
}
