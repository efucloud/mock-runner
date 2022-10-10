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

package definitions

import (
	"context"
	"k8s.io/klog/v2"
	"rogchap.com/v8go"
)

func runScript(position string, ctx context.Context, v8Context *v8go.Context, script string) (*v8go.Value, error) {
	valCh := make(chan *v8go.Value, 1)
	errCh := make(chan error, 1)
	go func() {
		val, err := v8Context.RunScript(script, "main.js")
		if err != nil {

			errCh <- err
			return
		}
		valCh <- val
	}()
	var terminateFunc = func() error {
		vm := v8Context.Isolate()
		vm.TerminateExecution()
		return <-errCh
	}
	select {
	case val := <-valCh:
		klog.V(4).Infof("%s javascript return value: %s", position, val)
		return val, nil
	case err := <-errCh:
		klog.V(4).Infof("%s javascript run err: %s", position, err.Error())
		return nil, err
	case <-ctx.Done():
		klog.V(4).Infof("%s javascript run done", position)
		return nil, terminateFunc()
	}
}
