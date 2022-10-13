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
	"fmt"
	"github.com/dop251/goja"
	"github.com/dop251/goja_nodejs/require"
	"github.com/efucloud/mock-runner/pkg/config"
	"k8s.io/klog/v2"
	"strings"
	"time"
)

type JavaScriptVM struct {
	jsRuntime *goja.Runtime
	script    string
}

func NewJavaScriptVM() *JavaScriptVM {
	rt := goja.New()
	time.AfterFunc(10*time.Second, func() {
		rt.Interrupt("javascript runs for more than 10 seconds")
	})
	console := rt.NewObject()
	console.Set("log", log)
	err := rt.Set("console", console)
	if err != nil {
		klog.Errorf("JavaScriptVM add console function failed, can't console log for javascript, err: %s",
			err.Error())
	}
	//todo node modules for mysqljs
	registry := require.NewRegistry(require.WithLoader(func(path string) ([]byte, error) {
		klog.V(4).Infof("try to load javascript module: %s", path)
		if strings.HasPrefix(path, "node_modules") {
			return nil, nil
		}
		data, exist := config.JavaScripts.Load(path)
		if !exist {
			return nil, fmt.Errorf("can't get module: %s", path)
		}
		klog.V(4).Infof("load javascript module: %s success", path)
		return []byte(data.(string)), nil
	}), require.WithGlobalFolders())
	registry.Enable(rt)
	jsVM := &JavaScriptVM{
		jsRuntime: rt,
	}
	return jsVM
}
func (jsVM *JavaScriptVM) AddObject(key string, value interface{}) {
	jsVM.jsRuntime.Set(key, value)
}
func (jsVM *JavaScriptVM) Exec() (goja.Value, error) {
	return jsVM.jsRuntime.RunString(jsVM.script)
}

func log(call goja.FunctionCall) goja.Value {
	str := call.Argument(0)
	klog.Info("javascript log: " + str.String())
	return str
}
