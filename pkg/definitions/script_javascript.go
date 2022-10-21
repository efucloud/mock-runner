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
	"encoding/json"
	"fmt"
	"github.com/dop251/goja"
	"github.com/dop251/goja_nodejs/require"
	"github.com/efucloud/mock-runner/pkg/config"
	"github.com/golang/protobuf/jsonpb"
	"github.com/hashicorp/go-multierror"
	"github.com/jhump/protoreflect/dynamic"
	jsoniter "github.com/json-iterator/go"
	"k8s.io/klog/v2"
	"net/http"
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
func preProcess(script string, req Request) (err error) {
	var (
		body interface{}
	)
	request := make(map[string]interface{})
	cookie := make(map[string]http.Cookie)
	if e := json.Unmarshal(req.RequestBody, &body); e == nil {
		request["body"] = body
	}
	request["externalData"] = req.ExternalData
	if req.Protocol == ProtocolHTTP {
		request["header"] = req.HttpRequest.Request.Header
		request["url"] = req.HttpRequest.Request.URL
		for _, c := range req.HttpRequest.Request.Cookies() {
			cookie[c.Name] = *c
		}
		request["cookie"] = cookie
		request["query"] = req.HttpRequest.Request.URL.Query()
		//todo get parameter from path and query
	} else if req.Protocol == ProtocolGRPC {
		request["header"] = req.GrpcRequest.Header
		request["url"] = req.GrpcRequest.Path
	}
	vm := NewJavaScriptVM()
	vm.script = script
	vm.AddObject("request", request)
	value, err := vm.Exec()
	if err != nil {
		klog.Errorf("javascript exec failed for: %s , err: %s", req.Name(), err.Error())
		return err
	}
	vm.jsRuntime.ClearInterrupt()
	obj := value.ToObject(vm.jsRuntime)
	data, err := obj.MarshalJSON()
	if err != nil {
		klog.Errorf("MarshalJSON failed for: %s , err: %s", req.Name(), err.Error())
		return err
	}
	err = jsoniter.Unmarshal(data, &req.ExternalData)
	return err
}
func postProcess(script string, req Request, response *Response) (err error) {
	request := make(map[string]interface{})
	cookie := make(map[string]http.Cookie)

	request["externalData"] = req.ExternalData
	if req.Protocol == ProtocolHTTP {
		request["header"] = req.HttpRequest.Request.Header
		request["url"] = req.HttpRequest.Request.URL
		for _, c := range req.HttpRequest.Request.Cookies() {
			cookie[c.Name] = *c
		}
		request["cookie"] = cookie
		request["query"] = req.HttpRequest.Request.URL.Query()
		//todo get parameter from path and query
	} else if req.Protocol == ProtocolGRPC {
		request["header"] = req.GrpcRequest.Header
		request["url"] = req.GrpcRequest.Path
	}
	vm := NewJavaScriptVM()
	vm.script = script
	vm.AddObject("request", request)
	vm.AddObject("response", response)
	value, err := vm.Exec()
	if err != nil {
		klog.Errorf("javascript exec failed for: %s , err: %s", req.Name(), err.Error())
		return err
	}
	vm.jsRuntime.ClearInterrupt()
	obj := value.ToObject(vm.jsRuntime)
	data, err := obj.MarshalJSON()
	if err != nil {
		klog.Errorf("MarshalJSON failed for: %s , err: %s", req.Name(), err.Error())
		return err
	}
	var t temp
	err = jsoniter.Unmarshal(data, &t)
	if err != nil {
		klog.Errorf("Unmarshal failed for: %s , err: %s", req.Name(), err.Error())
		return err
	} else {
		if len(t.Header) > 0 {
			if len(response.Header) == 0 {
				response.Header = make(map[string]string)
			}
			for k, v := range t.Header {
				response.Header[k] = v
			}
		}
		if len(t.Trailer) > 0 {
			if len(response.Trailer) == 0 {
				response.Trailer = make(map[string]string)
			}
			for k, v := range t.Trailer {
				response.Trailer[k] = v
			}
		}
		var body []byte
		body, err = json.Marshal(t.Body)
		if err != nil {
			klog.Errorf("Marshal failed for: %s, err: %s", req.Name(), err.Error())
		}
		if req.Protocol == ProtocolHTTP {
			if err == nil {
				response.SetResponseBody(body)
			} else {
				response.Code = http.StatusInternalServerError
				response.SetResponseBody([]byte(err.Error()))
			}

		} else if req.Protocol == ProtocolGRPC {
			if err == nil {
				message := dynamic.NewMessage(req.GrpcRequest.MD.GetOutputType())
				unmarshaler := &jsonpb.Unmarshaler{AllowUnknownFields: true}
				if err := message.UnmarshalJSONPB(unmarshaler, body); err != nil {
					err = multierror.Prefix(err, "failed to unmarshal: ")
					response.Code = Internal
				}
				binaryData, err := message.Marshal()
				if err != nil {
					err = multierror.Prefix(err, "failed to marshal: ")
					response.Code = Internal
				}
				response.Body = NewBytesMessage(binaryData)
			} else {
				response.Code = Internal
			}
		}
	}
	return err
}
