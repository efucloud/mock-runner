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
	"encoding/json"
	"fmt"
	"github.com/efucloud/mock-runner/pkg/config"
	jsoniter "github.com/json-iterator/go"
	"k8s.io/klog/v2"
	"net/http"
	"rogchap.com/v8go"
	"strings"
	"time"
)

type MockCondition struct {
	Simple *SimpleCondition `json:"simple,omitempty" yaml:"simple,omitempty"  hcl:"simple,block"`
	Script *ScriptCondition `json:"script,omitempty" yaml:"script,omitempty" hcl:"simple,block"`
}

func (c MockCondition) Type() string {
	if c.Simple != nil {
		return ConditionTypeSimple
	}
	return ConditionTypeScript
}
func (c MockCondition) Pass(req Request) (pass bool) {
	switch c.Type() {
	case ConditionTypeScript:
		if c.Script != nil {
			pass = c.Script.Pass(req)
		}
	case ConditionTypeSimple:
		if c.Simple != nil {
			pass = c.Simple.Pass(req)
		}
	}
	return
}

type CaseCondition interface {
	IsCaseCondition() bool
	Type() string
	Pass(req Request) bool
}

var _ CaseCondition = SimpleCondition{}
var _ CaseCondition = ScriptCondition{}

type SimpleCondition struct {
	LogicAnd bool          `json:"logicAnd,omitempty" yaml:"logicAnd" hcl:"logicAnd"`
	Items    []*AssertItem `json:"items,omitempty" yaml:"items" hcl:"items"`
}
type AssertItem struct {
	ValueFrom string      `json:"valueFrom,omitempty" yaml:"valueFrom" validate:"required"`
	Operator  string      `json:"operator,omitempty" yaml:"operator" validate:"required"`
	Value     interface{} `json:"value,omitempty" yaml:"value" validate:"required"`
}

func (c SimpleCondition) Errorf(format string, args ...interface{}) {
	klog.V(4).Info(fmt.Sprintf("SimpleCondition: %s", format), args)
}

func (c SimpleCondition) IsCaseCondition() bool {
	return true
}
func (c SimpleCondition) Type() string {
	return ConditionTypeSimple
}

//Pass check condition ValueFromPath  and  ValueFromQuery only for http
func (c SimpleCondition) Pass(req Request) (ok bool) {
	var extractValue interface{}
	ok = true
	for i := 0; i < len(c.Items); i++ {
		item := c.Items[i]
		if req.Protocol == ProtocolHTTP {
			if strings.HasPrefix(item.ValueFrom, ValueFromPath) {
				pathKey := strings.TrimSpace(item.ValueFrom[len(ValueFromPath):])
				extractValue = req.HttpRequest.PathParameter(pathKey)
			} else if strings.HasPrefix(item.ValueFrom, ValueFromQuery) {
				pathKey := strings.TrimSpace(item.ValueFrom[len(ValueFromQuery):])
				extractValue = req.HttpRequest.QueryParameter(pathKey)
			} else if strings.HasPrefix(item.ValueFrom, ValueFromHeader) {
				pathKey := strings.TrimSpace(item.ValueFrom[len(ValueFromHeader):])
				extractValue = req.HttpRequest.HeaderParameter(pathKey)
			} else if strings.HasPrefix(item.ValueFrom, ValueFromBody) {
				pathKey := strings.TrimSpace(item.ValueFrom[len(ValueFromBody):])
				extractValue, _ = req.GetValueFromRequestBody(req.RequestBody, pathKey)
				klog.V(4).Infof("path: %s, extractValue: %s", pathKey, extractValue)
			}
		} else if req.Protocol == ProtocolGRPC {
			if strings.HasPrefix(item.ValueFrom, ValueFromHeader) {
				pathKey := strings.TrimSpace(item.ValueFrom[len(ValueFromHeader):])
				extractValue = req.GrpcRequest.HeaderParameter(pathKey)
			} else if strings.HasPrefix(item.ValueFrom, ValueFromBody) {
				pathKey := strings.TrimSpace(item.ValueFrom[len(ValueFromBody):])
				extractValue, _ = req.GetValueFromRequestBody(req.RequestBody, pathKey)
			}
		}
		result, err := c.validator(extractValue, item.Value, item.Operator)
		if !result && err != nil {
			klog.Warningf("item: %s validator failed, err: %s",
				item.ValueFrom, err.Error())
		}
		if !result {
			ok = false
		} else {
			if !c.LogicAnd {
				return true
			}
			ok = ok == result
			if !ok {
				return false
			}
		}

	}
	return ok
}

func (c SimpleCondition) validator(value, extractValue interface{}, operator string) (success bool, err error) {
	if assertFunc, ok := AssertFunctions[operator]; ok {
		return assertFunc(c, extractValue, value), nil
	} else {
		err = fmt.Errorf("unsupport validator operator: %s", operator)
	}
	return
}

type ScriptCondition struct {
	Lang             string   `json:"lang,omitempty" yaml:"lang"`
	Content          string   `json:"content,omitempty" yaml:"content,omitempty" hcl:"content"`
	ExternalPackages []string `json:"externalPackages" yaml:"externalPackages"`
	ContentFromFile  string   `json:"contentFromFile,omitempty" yaml:"contentFromFile,omitempty" hcl:"contentFromFile"`
}

func (c ScriptCondition) IsCaseCondition() bool {
	return true
}
func (c ScriptCondition) Type() string {
	return ConditionTypeScript
}
func (c ScriptCondition) Pass(req Request) bool {
	switch c.Lang {
	case ScriptJavaScript, ScriptJS:
		return c.javascriptGenerateResult(req)
	case ScriptPython:
	case ScriptLua:
	default:
		klog.Errorf("unknown script: %s", c.Lang)
		return false

	}
	return true
}

func (s *ScriptCondition) javascriptGenerateResult(req Request) (ok bool) {
	vm := v8go.NewContext()
	var (
		err  error
		body interface{}
	)
	request := make(map[string]interface{})
	cookie := make(map[string]http.Cookie)

	if e := json.Unmarshal(req.RequestBody, &body); e == nil {
		request["body"] = body
	}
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
	requestRaw, err := jsoniter.MarshalToString(request)
	if err != nil {
		klog.Errorf("json marshal request failed, err: %s", err.Error())
		return ok
	}
	c, _cancel := context.WithTimeout(context.TODO(), 20*time.Second)
	defer _cancel()
	_, err = runScript("ScriptCondition: add request", c, vm, fmt.Sprintf("const request = %s", requestRaw))
	if err != nil {
		klog.Errorf("run javascript failed, err: %s", err.Error())

		return ok
	}
	c2, _cancel2 := context.WithTimeout(context.TODO(), 20*time.Second)
	defer _cancel2()
	if len(s.ContentFromFile) > 0 {
		if d, ok := config.MockData.Load(s.ContentFromFile); ok {
			s.Content = d.(string)
		}
	}
	value, err := runScript("ScriptCondition: run", c2, vm, s.Content)
	if err != nil {
		klog.Errorf("run javascript failed, err: %s", err.Error())
		return ok
	}
	result := strings.ToLower(value.String())
	if result == "true" || result == "1" || result == "t" {
		return true
	}
	return false
}
