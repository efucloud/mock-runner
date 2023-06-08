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
	"github.com/denisbrodbeck/machineid"
	"github.com/efucloud/common"
	"github.com/efucloud/common/signals"
	"github.com/efucloud/mock-runner/cmd/server/options"
	"github.com/efucloud/mock-runner/pkg/license"
	"github.com/efucloud/mock-runner/pkg/mock"
	"github.com/spf13/cobra"
	"k8s.io/klog/v2"
	"os"
	"strings"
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
	flags.StringVarP(&s.ProjectPath, "path", "p", "", "mock repo path")
	flags.StringVarP(&s.MeterBoardAddress, "meter-board", "m", "", "meter board workspace object upload address")
	flags.StringVarP(&s.CreativeCloudAddress, "address", "d", "http://localhost:9006", "creative cloud address")
	flags.StringVarP(&s.Developer, "developer", "u", "admin", "developer name")
	flags.BoolVarP(&s.Watch, "watch", "w", true, "watch path, if path's files changed will restart mock server to reload data")
	flags.IntVarP(&s.Port, "port", "a", 9001, "admin port, http port is metrics port+1, grpc port is metrics port+2")
	return cmd
}
func run(o *options.ServerRunOptions, stopCh <-chan struct{}) error {
	if len(o.CreativeCloudAddress) == 0 {
		o.CreativeCloudAddress = os.Getenv("EFUCLOUD_CREATIVE_CLOUD_ADDRESS")
	}
	if len(o.Developer) == 0 {
		o.Developer = os.Getenv("EFUCLOUD_DEVELOPER")
	}
	machId, _ := machineid.ID()
	user := common.GetWhiteList(machId)
	// user 不为空说明查到了白名单信息
	if len(user) != 0 {
		klog.Infof("user: %s in whitelist", user)
	} else {
		// 向creative-cloud注册客户端
		// 校验许可
		if err := license.Validate(o.Developer, o.CreativeCloudAddress); err != nil {
			klog.Fatal(err)
		} else {
			klog.Info("license validate success")
		}
	}
	o.MeterBoardAddress = strings.TrimSuffix(o.MeterBoardAddress, "/") + "/"
	server := mock.NewServer(o.ProjectPath, o.MeterBoardAddress, o.Port, o.Watch)
	server.Start(stopCh)
	return nil
}
