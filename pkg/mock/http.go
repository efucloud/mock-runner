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
	"github.com/efucloud/mock-runner/pkg/definitions"
	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"io/ioutil"
	"k8s.io/klog/v2"
	"net/http"
	"path"
	"strings"
)

type body struct {
	Name    string  `json:"name" yaml:"name"`
	Number  int     `json:"number" yaml:"number"`
	Message Message `json:"message" yaml:"message"`
}
type Message struct {
	Code int    `json:"code" yaml:"code"`
	Note string `json:"note" yaml:"note"`
}

func (m *Server) startHttpServer(stopCh <-chan struct{}) {
	err := m.httpServer.ListenAndServe()
	if err != nil {
		klog.Errorf("start http server filed, err: %s", err.Error())
	}
	<-stopCh
}

func (m *Server) loadStatic() {
	staticPath := path.Join(m.Path, StaticPath)
	_, err := ioutil.ReadDir(staticPath)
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
	klog.V(4).Infof("add %s to definitions", api.Unique())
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
	rb.Consumes(api.Spec.Consumes...).Produces(api.Spec.Produces...)
	rb.Doc(api.Description).Metadata(restfulspec.KeyOpenAPITags, api.GetLabelKeys())
	for _, param := range api.Spec.Parameters {
		switch param.Position {
		case "query":
			rb.Param(m.WebService.QueryParameter(param.Name, param.Description).DataType(param.Type).Required(param.Required))
		case "path":
			rb.Param(m.WebService.PathParameter(param.Name, param.Description).DataType(param.Type).Required(true))
		case "header":
			rb.Param(m.WebService.HeaderParameter(param.Name, param.Description).DataType(param.Type).Required(param.Required))
		default:
			klog.Warningf("unknown param position: %s", param.Position)
		}
	}
	if api.Spec.Method == http.MethodPatch || api.Spec.Method == http.MethodPost || api.Spec.Method == http.MethodPut {
		rb.Reads(body{})
	}
	m.WebService.Route(rb.To(restful.RouteFunction(APIHandler(&api))))

}

type APIDefinitionHandler func(req *restful.Request, resp *restful.Response)

func APIHandler(definition *definitions.MockDefinition) APIDefinitionHandler {
	klog.V(4).Infof("%s name: %s", definition.Unique(), definition.Name)
	return func(req *restful.Request, resp *restful.Response) {
		klog.V(4).Infof("MockDefinition: %s, RequestURI: %s", definition.Unique(), req.Request.RequestURI)
		data, _ := ioutil.ReadAll(req.Request.Body)

		res, err := definition.GetMockResponse(definitions.Request{
			Protocol:    definitions.ProtocolHTTP,
			HttpRequest: req,
			RequestBody: data,
		})
		if err == nil {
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
			resp.Write(res.Body.Bytes())
			for k, v := range res.Header {
				resp.Header().Set(k, v)
			}
		} else {
			resp.WriteHeader(http.StatusInternalServerError)
			resp.Write([]byte(err.Error()))
		}

	}

}
