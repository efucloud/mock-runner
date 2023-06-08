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

package mock

import (
	"encoding/json"
	"fmt"
	"github.com/efucloud/mock-runner/pkg/definitions"
	"github.com/efucloud/mock-runner/pkg/spec"
	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	gitspec "github.com/go-openapi/spec"
	"github.com/go-openapi/strfmt"
	"github.com/go-openapi/validate"
	"github.com/gorilla/websocket"
	"io"
	"k8s.io/klog/v2"
	"net/http"
	"os"
	"path"
	"strings"
	"time"
)

type body struct {
}
type Message struct {
	Code int    `json:"code" yaml:"code"`
	Note string `json:"note" yaml:"note"`
}

var upgrader = websocket.Upgrader{}

func (m *Server) startHttpServer(stopCh <-chan struct{}) {
	klog.Infof("will start http mock sever, port: %d", m.Port+1)
	err := m.httpServer.ListenAndServe()
	if err != nil {
		klog.Errorf("start http server filed, err: %s", err.Error())
	}
	<-stopCh
}

func (m *Server) loadStatic() {
	staticPath := path.Join(m.ProjectPath, StaticsPath)
	_, err := os.Open(staticPath)
	if err == nil {
		m.StaticHandler = http.FileServer(http.Dir(staticPath))
		klog.V(4).Infof("static dir: %s exist, will add static handler", staticPath)
		m.Container.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(staticPath))))
	} else {
		klog.Warningf("read file from static path: %s, will not provider static file server, err: %s", staticPath, err.Error())
	}

}
func (m *Server) loadHttp(mockPath string, api definitions.MockDefinition) {
	api.Spec.Method = strings.ToUpper(api.Spec.Method)
	defer m.lock.Unlock()
	m.lock.Lock()
	if f, exist := m.Apis[api.Unique()]; exist {
		klog.Warningf("%s exist, will be ignored, file path: %s, mock api has added file path: %s",
			api.Unique(), mockPath, f)
		return
	} else {
		m.Apis[api.Unique()] = mockPath
	}
	m.Mocks[api.Unique()] = api
	for k, v := range api.Labels {
		m.Labels[k] = v
	}
	// format api definition
	var rb *restful.RouteBuilder

	switch api.Spec.Method {
	case http.MethodGet:
		rb = m.WebService.GET(api.Spec.Path)
	case http.MethodPost:
		rb = m.WebService.POST(api.Spec.Path)
	case http.MethodPut:
		rb = m.WebService.PUT(api.Spec.Path)
	case http.MethodDelete:
		rb = m.WebService.DELETE(api.Spec.Path)
	case http.MethodPatch:
		rb = m.WebService.PATCH(api.Spec.Path)
	default:
		klog.Errorf("not support method: %s for api: %s, path; %s", api.Spec.Method, api.Name, api.Spec.Path)
	}
	// 请求
	if api.Spec.Method != http.MethodGet && api.Spec.Method != http.MethodHead {
		if len(api.Spec.RequestSchemaRef) > 0 && strings.HasPrefix(api.Spec.RequestSchemaRef, definitions.DefinitionRoot) {
			rb.Reads(api.Spec.RequestSchemaRef)
		} else {
			rb.Reads(body{})
		}

	}
	// 响应
	for code, res := range api.Spec.ResponseSchemaRefs {
		rb.Returns(code, res.Message, res.SchemaRef)
	}
	rb.Consumes(api.Spec.Consume).Produces(api.Spec.Produce)
	rb.Filter(FilterLog)
	if m.Config.AuthConfig != nil && api.Spec.NeedAuth {
		head := "Authorization"
		if len(m.Config.AuthConfig.Basics) > 0 {
			rb.Filter(FilterBasicAuth)
			if !m.Config.AuthConfig.HiddenHeader {
				rb.Param(m.WebService.HeaderParameter(head, "basic auth head").
					DataType("string").Required(true))
			}
		} else if m.Config.AuthConfig.OIDC != nil {
			rb.Filter(FilterOIDCAuth)
			if !m.Config.AuthConfig.HiddenHeader {
				rb.Param(m.WebService.HeaderParameter(m.Config.AuthConfig.OIDC.AuthorizationHead, "oauth2 auth head").
					DataType("string").Required(true))
			}
		}
	}
	rb.Notes(api.Description).Doc(api.Name).Metadata(restfulspec.KeyOpenAPITags, api.GetLabelKeys())
	for _, param := range api.Spec.Parameters {
		switch param.In {
		case "query":
			rb.Param(m.WebService.QueryParameter(param.Name, param.Description).DataType(param.Type).Required(param.Required))
		case "path":
			rb.Param(m.WebService.PathParameter(param.Name, param.Description).DataType(param.Type).Required(true))
		case "header":
			rb.Param(m.WebService.HeaderParameter(param.Name, param.Description).DataType(param.Type).Required(param.Required))
		default:
			klog.Warningf("unknown param in: %s", param.In)
		}
	}
	m.WebService.Route(rb.To(restful.RouteFunction(DefinitionHandler(&api, m.Definitions))))
	for _, ws := range m.WebService.Routes() {
		klog.Infof("router name: %s, method: %s, consumes: [%s], produces: [%s]  path: %s, root path: %s",
			ws.Doc, ws.Method, strings.Join(ws.Consumes, ";"), strings.Join(ws.Produces, ";"), ws.Path, m.WebService.RootPath())
	}
}

type APIDefinitionHandler func(req *restful.Request, resp *restful.Response)

func DefinitionHandler(def *definitions.MockDefinition, schemas map[string]spec.Schema) APIDefinitionHandler {
	klog.V(4).Infof("%s name: %s", def.Unique(), def.Name)
	if def.Spec.Protocol == definitions.ProtocolHTTP {
		return func(req *restful.Request, resp *restful.Response) {
			data, err := io.ReadAll(req.Request.Body)
			if err != nil {
				klog.Errorf("read request body failed, err: %s", err.Error())
			}
			// 请求数据校验
			if def.Spec.RequestDataValidate && len(def.Spec.RequestSchemaRef) != 0 {
				if def.Spec.Method != http.MethodGet && def.Spec.Method != http.MethodHead {
					// 获取请求的schema
					schemaRef := def.Spec.RequestSchemaRef
					if strings.HasPrefix(schemaRef, definitions.DefinitionRoot) {
						schemaRef = strings.TrimLeft(schemaRef, definitions.DefinitionRoot)
					}
					if schema, ok := schemas[schemaRef]; ok {
						// 转换包
						if schemaData, err := json.Marshal(schema); err == nil {
							schemaGit := new(gitspec.Schema)
							_ = json.Unmarshal(schemaData, schemaGit)
							input := map[string]interface{}{}
							_ = json.Unmarshal(data, &input)
							err = validate.AgainstSchema(schemaGit, input, strfmt.Default)
							if err != nil {
								_ = resp.WriteErrorString(http.StatusBadRequest,
									fmt.Sprintf("request data validate failed, err: %s", err.Error()))
								return
							}
						}
					}
				}
			}
			res, err := def.GetMockResponse(definitions.Request{
				Protocol:    definitions.ProtocolHTTP,
				HttpRequest: req,
				RequestBody: data,
			})
			if err == nil {
				// grpc to rest
				if res.Code < 17 {
					switch res.Code {
					case definitions.OK:
						resp.WriteHeader(http.StatusOK)
					case definitions.NotFound:
						resp.WriteHeader(http.StatusNotFound)
					case definitions.Internal:
					default:
						resp.WriteHeader(http.StatusInternalServerError)
					}
				} else {
					resp.WriteHeader(res.Code)
				}
				for k, v := range res.Header {
					resp.Header().Set(k, v)
				}
				if t, _ := res.Header["Content-Type"]; t == definitions.MIME_JSON {
					_ = resp.WriteHeaderAndJson(res.Code, res.Body, t)
				} else {
					_, _ = resp.Write(res.Body.Bytes())
				}
			} else {
				resp.WriteHeader(http.StatusInternalServerError)
				_, _ = resp.Write([]byte(err.Error()))
			}
		}
	} else if def.Spec.Protocol == definitions.ProtocolWebSocket {
		return func(req *restful.Request, resp *restful.Response) {
			klog.V(4).Infof("%s", def.Unique())
			c, err := upgrader.Upgrade(resp.ResponseWriter, req.Request, nil)
			if err != nil {
				klog.Errorf("%s, websocket Upgrade failed, err: %s", def.Unique(), err.Error())
				_ = resp.WriteError(http.StatusBadRequest, err)
				return
			}
			defer c.Close()
			if def.Spec.SocketConfig.WaitClientMessage {
				for {
					mt, message, err := c.ReadMessage()
					if err != nil {
						klog.Errorf("%s, err: %s", def.Unique(), err.Error())
						return
					}
					klog.V(4).Infof("%s, message type: %d, message; %s", def.Unique(), mt, string(message))
					res, err := def.GetMockResponse(definitions.Request{
						Protocol:    definitions.ProtocolHTTP,
						HttpRequest: req,
						RequestBody: message,
					})
					if err != nil {
						klog.Errorf("%s, err: %s", def.Unique(), err.Error())
						return
					}
					err = c.WriteMessage(mt, res.Body.Bytes())
					if err != nil {
						klog.Errorf("%s, err: %s", def.Unique(), err.Error())
						return
					}
				}
			} else {
				klog.V(4).Infof("%s, period: %s", def.Unique(), def.Spec.SocketConfig.Period.String())
				tick := time.Tick(def.Spec.SocketConfig.Period)
				for {
					select {
					case <-tick:
						klog.V(4).Infof("%s, timestamp: %d, ready to send message", def.Unique(), time.Now().Unix())
						res, err := def.GetMockResponse(definitions.Request{
							Protocol:    definitions.ProtocolHTTP,
							HttpRequest: req,
						})
						if err != nil {
							klog.Errorf("%s, err: %s", def.Unique(), err.Error())
							return
						}
						if def.Spec.SocketConfig.IsJson {
							klog.V(4).Infof("%s response data is json format", def.Unique())
							err = c.WriteJSON(res.Body.Bytes())
							if err != nil {
								klog.Errorf("%s, err: %s", def.Unique(), err.Error())
								return
							}
						} else {
							err = c.WriteMessage(websocket.TextMessage, res.Body.Bytes())
							if err != nil {
								klog.Errorf("%s, err: %s", def.Unique(), err.Error())
								return
							}
						}
					default:
						continue
					}
				}
			}
		}
	} else if def.Spec.Protocol == definitions.ProtocolSocketIO {
		return func(req *restful.Request, resp *restful.Response) {
			resp.WriteHeader(http.StatusInternalServerError)
			_, _ = resp.Write([]byte("unsupported protocol:" + def.Spec.Protocol))
		}
	} else {
		return func(req *restful.Request, resp *restful.Response) {
			resp.WriteHeader(http.StatusInternalServerError)
			_, _ = resp.Write([]byte("unsupported protocol:" + def.Spec.Protocol))
		}
	}
}
