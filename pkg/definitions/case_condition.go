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
	"k8s.io/klog/v2"
	"net/http"
	"regexp"
	"strings"
)

type MockCondition struct {
	Simple *SimpleCondition `json:"simple,omitempty" yaml:"simple,omitempty"`
	Script *ScriptCondition `json:"script,omitempty" yaml:"script,omitempty"`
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
	LogicAnd bool          `json:"logicAnd,omitempty" yaml:"logicAnd"`
	Items    []*AssertItem `json:"items,omitempty" yaml:"items"`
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
		if strings.HasPrefix(item.ValueFrom, ValueFromPathRegex) && len(item.ValueFrom) > len(ValueFromPathRegex)+1 {
			reg := regexp.MustCompile(strings.TrimSpace(item.ValueFrom[len(ValueFromPathRegex):]))
			if req.Protocol == ProtocolGRPC {
				extractValue = reg.FindString(req.GrpcRequest.Path)
			} else {
				extractValue = reg.FindString(req.HttpRequest.Request.URL.String())
			}
		} else if strings.HasPrefix(item.ValueFrom, ValueFromPath) && len(item.ValueFrom) > len(ValueFromPath)+1 {
			pathKey := strings.TrimSpace(item.ValueFrom[len(ValueFromPath):])
			extractValue = req.HttpRequest.PathParameter(pathKey)
		} else if strings.HasPrefix(item.ValueFrom, ValueFromQuery) && len(item.ValueFrom) > len(ValueFromQuery)+1 {
			pathKey := strings.TrimSpace(item.ValueFrom[len(ValueFromQuery):])
			extractValue = req.HttpRequest.QueryParameter(pathKey)
		} else if strings.HasPrefix(item.ValueFrom, ValueFromHeader) && len(item.ValueFrom) > len(ValueFromHeader)+1 {
			pathKey := strings.TrimSpace(item.ValueFrom[len(ValueFromHeader):])
			extractValue = req.HttpRequest.HeaderParameter(pathKey)
		} else if strings.HasPrefix(item.ValueFrom, ValueFromBody) {
			var pathKey string
			if len(item.ValueFrom) > len(ValueFromBody)+1 {
				pathKey = strings.TrimSpace(item.ValueFrom[len(ValueFromBody):])
				extractValue, _ = req.GetValueFromRequestBody(req.RequestBody, pathKey)
			} else if len(item.ValueFrom) == len(ValueFromBody) {
				extractValue = string(req.RequestBody)
			}
			klog.V(4).Infof("path: %s, extractValue: %s", pathKey, extractValue)
		} else if strings.HasPrefix(item.ValueFrom, ValueFromBodyRegex) && len(item.ValueFrom) > len(ValueFromBodyRegex)+1 {
			reg := regexp.MustCompile(strings.TrimSpace(item.ValueFrom[len(ValueFromBodyRegex):]))
			extractValue = reg.FindAllString(string(req.RequestBody), -1)
		} else if strings.HasPrefix(item.ValueFrom, ValueFromExternalData) && len(item.ValueFrom) > len(ValueFromExternalData)+1 {
			key := strings.TrimSpace(item.ValueFrom[len(ValueFromExternalData):])
			if v, ex := req.ExternalData[key]; ex {
				extractValue = v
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
	Lang             string            `json:"lang,omitempty" yaml:"lang"`
	Content          string            `json:"content,omitempty" yaml:"content,omitempty"`
	RequireModules   []string          `json:"requireModules,omitempty" yaml:"requireModules,omitempty"`
	RequireMockDatas map[string]string `json:"requireMockDatas,omitempty" yaml:"requireMockDatas,omitempty"`
	ContentFromFile  string            `json:"contentFromFile,omitempty" yaml:"contentFromFile,omitempty"`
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
		return c.javaScriptGenerateResult(req)
	case ScriptPython:
	case ScriptLua:
	default:
		klog.Errorf("unknown script: %s", c.Lang)
		return false

	}
	return true
}

func (s *ScriptCondition) javaScriptGenerateResult(req Request) (ok bool) {
	var (
		err  error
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
	vm.script = s.Content
	vm.AddObject("request", request)
	value, err := vm.Exec()
	if err != nil {
		klog.Errorf("javascript exec failed for: %s , err: %s", err.Error(), req.Name())
		return false
	}

	result := strings.ToLower(value.String())
	if result == "true" || result == "1" || result == "t" {
		return true
	}
	return false
}
