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
	"github.com/emicklei/go-restful/v3"
	"github.com/golang/protobuf/proto"
	"github.com/jhump/protoreflect/desc"
	"github.com/tidwall/gjson"
	"strings"
)

// Message defines a generic message interface
type Message interface {
	proto.Message
	json.Marshaler
	json.Unmarshaler

	proto.Marshaler
	Bytes() []byte
}

// Request request data
type Request struct {
	Protocol    string           `json:"protocol" yaml:"protocol"`
	HttpRequest *restful.Request `json:"-" yaml:"-"`
	GrpcRequest GrpcRequest
	//request body
	RequestBody []byte
	// 额外数据，比如对请求数据解密提取数据内容可以放到该处
	ExternalData map[string]interface{}
}

func (req *Request) Name() (name string) {
	if ProtocolGRPC == req.Protocol {
		name = fmt.Sprintf("Protocol: %s, ProjectPath: %s", req.Protocol, req.GrpcRequest.Path)
	} else {
		name = fmt.Sprintf("Protocol: %s, ProjectPath: %s", req.Protocol, req.HttpRequest.Request.RequestURI)
	}
	return name
}

type GrpcRequest struct {
	Method string            `json:"method"`
	Host   string            `json:"host"`
	Path   string            `json:"path"`
	Header map[string]string `json:"header"`
	Body   Message           `json:"body"`
	MD     *desc.MethodDescriptor
}

func (gr Request) GetValueFromRequestBody(data []byte, path string) (value string, err error) {
	if gr.Protocol == ProtocolHTTP {
		var requestType string
		requestType = gr.HttpRequest.HeaderParameter("Content-Type")
		if len(requestType) == 0 {
			requestType = gr.HttpRequest.HeaderParameter("content-type")
		} else {
			for k, v := range gr.HttpRequest.Request.Header {
				if strings.ToLower(k) == "content-type" {
					requestType = v[0]
				}
			}
		}
		if requestType == MIME_JSON {
			value = gjson.Get(string(data), path).String()
		}
		if gr.HttpRequest.HeaderParameter("Content-Type") == MIME_JSON {

		}
	}
	return
}
func (gr GrpcRequest) BodyParameter(pathKey string) (value string) {
	//todo
	return
}
func (gr GrpcRequest) HeaderParameter(name string) (value string) {
	value, _ = gr.Header[name]
	return
}

// Response defines the response structure
type Response struct {
	Code    int               `json:"code" yaml:"code"`
	Header  map[string]string `json:"header" yaml:"header"`
	Body    Message           `json:"body" yaml:"body"`
	Trailer map[string]string `json:"trailer" yaml:"trailer"`
}

// BytesMessage is the simple implement of Message
type BytesMessage struct {
	data []byte
}

// NewBytesMessage is used to init BytesMessage
func NewBytesMessage(data []byte) Message {
	return &BytesMessage{
		data: data,
	}
}

// Reset implements the proto.Message interface
func (b *BytesMessage) Reset() {}

// String implements the proto.Message interface
func (b *BytesMessage) String() string {
	return string(b.data)
}

// ProtoMessage implements the proto.Message interface
func (b *BytesMessage) ProtoMessage() {}

// Marshal implements the proto.Marshaler interface
func (b *BytesMessage) Marshal() ([]byte, error) {
	return b.data, nil
}

// UnmarshalJSON implements the json.UnmarshalJSON interface
func (b *BytesMessage) UnmarshalJSON(data []byte) error {
	b.data = data
	return nil
}

// MarshalJSON implements the json.Marshaler interface
func (b *BytesMessage) MarshalJSON() ([]byte, error) {
	if len(b.data) == 0 {
		return []byte(`null`), nil
	}
	return b.data, nil
}

// Bytes used to return native data
func (b *BytesMessage) Bytes() []byte {
	return b.data
}

func (r *Response) SetResponseBody(body []byte) {
	r.Body = NewBytesMessage(body)
}
