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
	"github.com/efucloud/mock-runner/pkg/config"
	"github.com/ghodss/yaml"
	"github.com/golang/protobuf/jsonpb"
	"github.com/hashicorp/go-multierror"
	"github.com/jhump/protoreflect/dynamic"
	jsoniter "github.com/json-iterator/go"
	"k8s.io/klog/v2"
	"net/http"
	"strings"
)

type MockResponse struct {
	Simple *SimpleResponse `json:"simple,omitempty" yaml:"simple,omitempty"`
	Script *ScriptResponse `json:"script,omitempty" yaml:"script,omitempty"`
}

func (c *MockResponse) Type() string {
	if c.Simple != nil {
		return ResponseTypeSimple
	}
	return ResponseTypeScript
}
func (c MockResponse) generate(req Request, produce string) (res Response, err error) {
	if c.Type() == ResponseTypeSimple {
		return c.Simple.getResponse(req, produce)
	} else if c.Type() == ResponseTypeScript {
		return c.Script.getResponse(req)
	}
	return
}

type SimpleResponse struct {
	Code    int                 `json:"code,omitempty" yaml:"code,omitempty" `
	Header  map[string]string   `json:"header,omitempty" yaml:"header,omitempty"`
	Trailer map[string]string   `json:"trailer,omitempty" yaml:"trailer,omitempty"`
	Body    *SimpleResponseBody `json:"body,omitempty" yaml:"body,omitempty" validate:"required"`
}
type SimpleResponseBody struct {
	Content         string `json:"content,omitempty" yaml:"content,omitempty"`
	ContentFromFile string `json:"contentFromFile,omitempty" yaml:"contentFromFile,omitempty"`
}

func (c SimpleResponse) Type() string {
	return ResponseTypeSimple
}
func (c SimpleResponse) getResponse(req Request, produce string) (response Response, err error) {
	response.Header = c.Header
	response.Code = c.Code
	response.Trailer = c.Trailer
	var body []byte
	if len(c.Body.Content) > 0 {
		body = []byte(c.Body.Content)
	} else if len(c.Body.ContentFromFile) > 0 {
		if data, ok := config.MockData.Load(c.Body.ContentFromFile); ok {
			if produce == MIME_JSON && (strings.HasSuffix(c.Body.ContentFromFile, ".yaml") ||
				strings.HasSuffix(c.Body.ContentFromFile, ".yml")) {
				if body, err = yaml.YAMLToJSON([]byte(data.(string))); err == nil {
				} else {
					klog.Errorf("YAMLToJSON failed, file path: %s, err: %s", c.Body.ContentFromFile, err.Error())
				}
			} else {
				body = []byte(data.(string))
			}
		} else {
			err = fmt.Errorf("can't get response body from: %s", c.Body.ContentFromFile)
		}
	}
	response.Header = c.Header
	response.Code = c.Code
	if req.Protocol == ProtocolHTTP {
		if err == nil {
			response.SetResponseBody(body)
		} else {
			response.Code = http.StatusInternalServerError
			response.SetResponseBody([]byte(err.Error()))
		}

	} else if req.Protocol == ProtocolGRPC {
		response.Header = c.Header
		response.Trailer = c.Trailer
		message := dynamic.NewMessage(req.GrpcRequest.MD.GetOutputType())
		if err := message.UnmarshalJSONPB(&jsonpb.Unmarshaler{}, body); err != nil {
			err = multierror.Prefix(err, "failed to unmarshal: ")
			response.Code = Internal
		}
		binaryData, err := message.Marshal()
		if err != nil {
			err = multierror.Prefix(err, "failed to marshal: ")
			response.Code = Internal
		}
		response.Body = NewBytesMessage(binaryData)
	}
	return response, err
}

type ScriptResponse struct {
	Lang             string            `json:"lang,omitempty" yaml:"lang,omitempty"`
	RequireModules   []string          `json:"requireModules,omitempty" yaml:"requireModules,omitempty"`
	RequireMockDatas map[string]string `json:"requireMockDatas" yaml:"requireMockDatas"`
	Content          string            `json:"content,omitempty" yaml:"content,omitempty"`
	ContentFromFile  string            `json:"contentFromFile,omitempty" yaml:"contentFromFile,omitempty"`
}

func (c ScriptResponse) Type() string {
	return ResponseTypeScript
}
func (c ScriptResponse) getResponse(req Request) (response Response, err error) {
	if len(c.ContentFromFile) > 0 {
		if data, ok := config.MockData.Load(c.ContentFromFile); ok {
			c.Content = data.(string)
		} else {
			err = fmt.Errorf("can't get response body from: %s", c.ContentFromFile)
		}
	}
	if err != nil {
		return response, err
	}
	if c.Lang == ScriptJavaScript || c.Lang == ScriptJS {
		response, err = c.javaScriptGenerateResponse(req)
	} else {
		err = fmt.Errorf("unsupport script: %s", c.Lang)
	}
	return response, err
}

type temp struct {
	Code    int               `json:"code" yaml:"code"`
	Header  map[string]string `json:"header" yaml:"header"`
	Body    interface{}       `json:"body" yaml:"body"`
	Trailer map[string]string `json:"trailer" yaml:"trailer"`
}

func (s *ScriptResponse) javaScriptGenerateResponse(req Request) (response Response, err error) {
	request := make(map[string]interface{})
	cookie := make(map[string]http.Cookie)
	var body interface{}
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
		klog.Errorf("javascript exec failed for: %s , err: %s", req.Name(), err.Error())
		return response, err
	}
	vm.jsRuntime.ClearInterrupt()
	obj := value.ToObject(vm.jsRuntime)
	data, err := obj.MarshalJSON()
	if err != nil {
		klog.Errorf("MarshalJSON failed for: %s , err: %s", req.Name(), err.Error())
		return response, err
	}
	var t temp
	err = jsoniter.Unmarshal(data, &t)
	if err != nil {
		klog.Errorf("Unmarshal failed for: %s , err: %s", req.Name(), err.Error())
		return response, err
	} else {
		response.Code = t.Code
		response.Header = t.Header
		response.Trailer = t.Trailer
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
	return response, err
}
