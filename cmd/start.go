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

package main

import (
	"flag"
	"github.com/efucloud/mock-runner/cmd/generate"
	"github.com/efucloud/mock-runner/cmd/scaffold"
	"github.com/efucloud/mock-runner/cmd/server"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"k8s.io/klog/v2"
	"math/rand"
	"os"
	"runtime"
	"time"
)

func commandRoot() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:  "mock-runner",
		Long: `http api mock server`,
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
			os.Exit(2)
		},
	}
	rootCmd.Flags().SortFlags = true
	klog.InitFlags(nil)
	pflag.CommandLine.AddGoFlag(flag.CommandLine.Lookup("v"))
	pflag.CommandLine.AddGoFlag(flag.CommandLine.Lookup("logtostderr"))
	pflag.CommandLine.Set("logtostderr", "true")

	rootCmd.AddCommand(server.NewRunnerServerCommand())
	rootCmd.AddCommand(scaffold.NewScaffoldCommand())
	rootCmd.AddCommand(generate.NewGenerateCommand())
	return rootCmd
}

func main() {
	rand.Seed(time.Now().UTC().UnixNano())
	if len(os.Getenv("GOMAXPROCS")) == 0 {
		runtime.GOMAXPROCS(runtime.NumCPU())
	}
	defer klog.Flush() // flushes all pending log I/O
	command := commandRoot()
	command.Execute()
}
