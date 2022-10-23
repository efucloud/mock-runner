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
	"github.com/efucloud/mock-runner/pkg/config"
	"github.com/go-playground/validator/v10"
	"net/http"
	"strings"
	"time"
)

type TypeMeta struct {
	Version string `json:"version" yaml:"version" validate:"oneof=v1"`
	Kind    string `json:"kind" yaml:"kind" validate:"oneof=APIDefinition"`
}
type Metadata struct {
	Name        string            `json:"name" yaml:"name"  validate:"required"`
	Labels      map[string]string `json:"labels,omitempty" yaml:"labels,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty" yaml:"annotations,omitempty"`
	Note        string            `json:"note,omitempty" yaml:"note,omitempty"`
	Description string            `json:"description,omitempty" yaml:"description,omitempty"`
}
type MockDefinition struct {
	TypeMeta `json:",inline" yaml:",inline"`
	Metadata `json:"metadata" yaml:"metadata"`
	Spec     *MockDefinitionSpec `json:"spec" yaml:"spec"  validate:"required"`
}

type MockDefinitionSpec struct {
	Protocol     string              `json:"protocol" yaml:"protocol"  validate:"oneof=http grpc websocket socketio"`
	Method       string              `json:"method" yaml:"method" validate:"required"`
	Request      *Schemas            `json:"request,omitempty" yaml:"request,omitempty"`
	Responses    map[string]*Schemas `json:"responses,omitempty" yaml:"responses,omitempty"`
	Path         string              `json:"path" yaml:"path" validate:"required"`
	Consumes     []string            `json:"consumes,omitempty" yaml:"consumes,omitempty"`
	Produces     []string            `json:"produces,omitempty" yaml:"produces,omitempty"`
	Parameters   []Parameter         `json:"parameters,omitempty" yaml:"parameters,omitempty"`
	Cases        []*MockCase         `json:"cases" yaml:"cases" validate:"required"`
	SocketConfig *SocketConfig       `json:"socketConfig,omitempty" yaml:"socketConfig,omitempty"`
}
type Parameter struct {
	In          string      `json:"in" yaml:"in"  validate:"oneof=query path head"`
	Format      string      `json:"format,omitempty" json:"format,omitempty"`
	Title       string      `json:"title,omitempty" yaml:"title,omitempty"`
	Default     interface{} `json:"default,omitempty" yaml:"default,omitempty"`
	Name        string      `json:"name" yaml:"name" validate:"required"`
	Description string      `json:"description,omitempty" yaml:"description" validate:"required"`
	Type        string      `json:"type,omitempty" yaml:"type" validate:"oneof=string number bool"`
	Required    bool        `json:"required,omitempty" yaml:"required"`
}
type MockCase struct {
	Name        string         `json:"name" yaml:"name" validate:"required"`
	Condition   *MockCondition `json:"condition,omitempty" json:"condition,omitempty"`
	Response    *MockResponse  `json:"response" yaml:"response"`
	PreProcess  string         `json:"preProcess,omitempty" yaml:"preProcess,omitempty"`
	PostProcess string         `json:"postProcess,omitempty" yaml:"postProcess,omitempty"`
}
type SocketConfig struct {
	// 周期发送时的间隔
	Period            time.Duration `json:"period" yaml:"period"`
	WaitClientMessage bool          `json:"waitClientMessage,omitempty" yaml:"waitClientMessage,omitempty"`
	IsJson            bool          `json:"isJson,omitempty" yaml:"isJson,omitempty"`
}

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
func (o MockDefinition) GetLabelKeys() (keys []string) {
	for _, key := range o.Labels {
		keys = append(keys, key)
	}
	return
}

func (def *MockDefinition) Unique() string {
	return fmt.Sprintf("protocol: %s, method: %s path: %s", def.Spec.Protocol, def.Spec.Method, def.Spec.Path)
}
func (def *MockDefinition) Default() {
	if len(def.Kind) == 0 {
		def.Kind = Kind
	}
	if len(def.Version) == 0 {
		def.Version = Version
	}
	if def.Spec == nil {
		def.Spec = &MockDefinitionSpec{}
	}
	def.Spec.Protocol = strings.ToLower(def.Spec.Protocol)
	if len(def.Spec.Protocol) == 0 {
		def.Spec.Protocol = ProtocolHTTP
	}
	if def.Spec.Protocol == "ws" || def.Spec.Protocol == "wss" {
		def.Spec.Protocol = ProtocolWebSocket
	}
	if def.Spec.Protocol == ProtocolWebSocket {
		def.Spec.Method = http.MethodGet
	}
	if !strings.HasPrefix(def.Spec.Path, "/") {
		def.Spec.Path = "/" + def.Spec.Path
	}
	if def.Spec.Protocol == ProtocolGRPC {
		def.Spec.Method = http.MethodPost
	}
	if len(def.Spec.Consumes) == 0 {
		def.Spec.Consumes = []string{MIME_JSON}
	}
	if len(def.Spec.Produces) == 0 {
		def.Spec.Produces = []string{MIME_JSON}
	}

}
func (def *MockDefinition) Validator() (errs []error) {
	var valid *validator.Validate
	valid = validator.New()
	if e := valid.Struct(def); e != nil {
		errs = append(errs, e)
	}
	if def.Kind != Kind {
		errs = append(errs, fmt.Errorf("kind: %s is not %s", def.Kind, Kind))
		return
	}
	if len(def.Name) == 0 {
		errs = append(errs, errors.New("name is empty"))
	}
	if len(def.Spec.Method) == 0 {
		errs = append(errs, errors.New("method is empty"))
	}
	if len(def.Spec.Path) == 0 {
		errs = append(errs, errors.New("path is empty"))
	}
	if len(def.Spec.Cases) == 0 {
		errs = append(errs, errors.New("cases is empty"))
	}
	if def.Spec.Protocol == ProtocolGRPC {
		//todo trailer parameters
		for _, param := range def.Spec.Parameters {
			if param.In != "header" {
				errs = append(errs, fmt.Errorf("parameters only support header, param: %s value is: %s",
					param.Name, param.In))
			}
		}

	}
	for _, c := range def.Spec.Cases {
		//condition can be empty
		if c.Response == nil {
			errs = append(errs, errors.New("response is empty "))
			continue
		}
		cType := ""
		if c.Condition == nil {
			cType = ConditionTypeSimple
		} else {
			cType = c.Condition.Type()
		}
		if cType != ConditionTypeScript && cType != ConditionTypeSimple {
			errs = append(errs, fmt.Errorf("upsupport condition type: %s", cType))
		}
		if def.Spec.Protocol == ProtocolGRPC {
			if c.Response.Simple != nil && c.Response.Simple.Code > Unauthenticated {
				errs = append(errs, fmt.Errorf("grpc response code must less than: %d current is: %d",
					Unauthenticated, c.Response.Simple.Code))
			}
		}
		var prefix []string
		if def.Spec.Protocol == ProtocolGRPC {
			prefix = []string{ValueFromHeader, ValueFromHeader}
		} else if def.Spec.Protocol == ProtocolHTTP {
			prefix = []string{ValueFromHeader, ValueFromHeader, ValueFromBody, ValueFromQuery, ValueFromPath}
		}
		if cType == ConditionTypeSimple {
			if c.Condition == nil {
				return
			}
			for _, item := range c.Condition.Simple.Items {
				ok := false
				for _, pre := range prefix {
					if strings.HasPrefix(item.ValueFrom, pre) {
						ok = true
					}
				}
				if !ok {
					errs = append(errs, fmt.Errorf("%s simple condition support: %s; unsupport value from: %s",
						def.Spec.Protocol, strings.Join(prefix, ";"), item.ValueFrom))
				}
				if _, ok := AssertFunctions[item.Operator]; !ok {
					errs = append(errs, fmt.Errorf("simple condition upsurpport operator: %s", item.Operator))
				}
			}
		}

	}
	return
}

func (mc MockCase) getResponse(req Request) (res Response, err error) {
	if len(mc.PreProcess) > 0 {
		err = mc.preProcess(req)
		if err != nil {
			return res, err
		}
	}
	if mc.Condition == nil || mc.Condition.Pass(req) ||
		(mc.Condition.Simple == nil && mc.Condition.Script == nil) {
		if mc.Response != nil {
			res, err = mc.Response.generate(req)
		} else {
			err = errors.New("response is empty")
		}
	} else {
		err = errors.New("condition is not pass")
	}
	// need to preprocess response data before return to client
	// modify data, encrypt data  ...
	if len(mc.PostProcess) > 0 {
		res, err = mc.postProcess(req, res)
	}
	return
}
func (mc MockCase) postProcess(req Request, response Response) (res Response, err error) {
	if data, ok := config.MockData.Load(mc.PostProcess); ok {
		err = postProcess(data.(string), req, &response)
	} else {
		err = fmt.Errorf("can't get script: %s for case: %s", mc.PostProcess, mc.Name)
	}
	return res, err
}
func (mc MockCase) preProcess(req Request) (err error) {
	if data, ok := config.MockData.Load(mc.PreProcess); ok {
		err = preProcess(data.(string), req)
	} else {
		err = fmt.Errorf("can't get script: %s for case: %s", mc.PreProcess, mc.Name)
	}
	return err
}
