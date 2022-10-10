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
	"errors"
	"fmt"
	"github.com/efucloud/mock-runner/pkg/embeds"
	"k8s.io/klog/v2"
	"net/http"
	"time"

	"context"
	"encoding/json"
	"github.com/efucloud/mock-runner/pkg/config"
	"github.com/golang/protobuf/jsonpb"
	"github.com/hashicorp/go-multierror"
	"github.com/jhump/protoreflect/dynamic"
	jsoniter "github.com/json-iterator/go"
	"rogchap.com/v8go"
)

func (o MockDefinition) GetMockResponse(req Request) (res Response, err error) {
	for _, c := range o.Spec.Cases {
		res, err = c.getResponse(req)
		if err == nil {
			return res, err
		}
	}
	if err != nil {
		if o.Spec.Protocol == ProtocolHTTP {
			res.Code = http.StatusNotFound
		} else if o.Spec.Protocol == ProtocolGRPC {
			res.Code = NotFound
		}
		err = errors.New("mock definition no case condition match for request")
	}
	return res, err
}

type SimpleResponse struct {
	Code    int                 `json:"code,omitempty" yaml:"code,omitempty"  hcl:"code"`
	Header  map[string]string   `json:"header,omitempty" yaml:"header,omitempty" hcl:"header"`
	Trailer map[string]string   `json:"trailer,omitempty" yaml:"trailer,omitempty" hcl:"trailer"`
	Body    *SimpleResponseBody `json:"body,omitempty" yaml:"body,omitempty" validate:"required"`
}
type SimpleResponseBody struct {
	Content         string `json:"content,omitempty" yaml:"content,omitempty" hcl:"content"`
	ContentFromFile string `json:"contentFromFile,omitempty" yaml:"contentFromFile,omitempty" hcl:"contentFromFile"`
}

func (c SimpleResponse) Type() string {
	return ResponseTypeSimple
}
func (c SimpleResponse) getResponse(req Request) (response Response, err error) {
	response.Header = c.Header
	response.Code = c.Code
	response.Trailer = c.Trailer
	var body []byte
	if len(c.Body.Content) > 0 {
		body = []byte(c.Body.Content)
	} else if len(c.Body.ContentFromFile) > 0 {
		if data, ok := config.MockData.Load(c.Body.ContentFromFile); ok {
			body = []byte(data.(string))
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
	Lang             string   `json:"lang,omitempty" yaml:"lang,omitempty" hcl:"lang"`
	ExternalPackages []string `json:"externalPackages" yaml:"externalPackages"`
	Content          string   `json:"content,omitempty" yaml:"content,omitempty" hcl:"content"`
	ContentFromFile  string   `json:"contentFromFile,omitempty" yaml:"contentFromFile,omitempty" hcl:"contentFromFile"`
}

func (c ScriptResponse) Type() string {
	return ResponseTypeScript
}
func (c ScriptResponse) getResponse(req Request) (response Response, err error) {
	if c.Lang == ScriptJavaScript || c.Lang == ScriptJS {
		response, err = c.javascriptGenerateResponse(req)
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

func (s *ScriptResponse) javascriptGenerateResponse(req Request) (response Response, err error) {
	vm := v8go.NewContext()
	if err != nil {
		return response, err
	}
	request := make(map[string]interface{})
	cookie := make(map[string]http.Cookie)
	var body interface{}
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
		return response, err
	}
	c, _cancel := context.WithTimeout(context.TODO(), 20*time.Second)
	defer _cancel()
	_, err = runScript("ScriptResponse: add request", c, vm, fmt.Sprintf("const request = %s", requestRaw))
	if err != nil {
		return response, err
	}
	if mockjs := embeds.GetMockJs(); len(mockjs) > 0 {
		klog.V(4).Infof("will add mock.js")
		_, err = runScript("ScriptResponse: add mock.js", c, vm, fmt.Sprintf("%s", embeds.GetMockJs()))
		if err != nil {
			return response, err
		}
	}

	if len(s.ContentFromFile) > 0 {
		if d, ok := config.MockData.Load(s.ContentFromFile); ok {
			s.Content = d.(string)
		}
	}
	value, err := runScript("ScriptResponse: run", c, vm, s.Content)
	if err != nil {
		return response, err
	}
	responseRaw, err := value.MarshalJSON()
	if err != nil {
		return response, err
	}
	var t temp
	err = jsoniter.Unmarshal(responseRaw, &t)
	if err != nil {
		klog.Error(err)
		return response, err
	} else {
		response.Code = t.Code
		response.Header = t.Header
		response.Trailer = t.Trailer
		var body []byte
		body, err = json.Marshal(t.Body)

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
