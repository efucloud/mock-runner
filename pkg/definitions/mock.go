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
	Description string            `json:"description,omitempty" yaml:"description,omitempty"`
}
type MockDefinition struct {
	TypeMeta `json:",inline" yaml:",inline"`
	Metadata `json:"metadata" yaml:"metadata"`
	Spec     *MockDefinitionSpec `json:"spec" yaml:"spec"  validate:"required"`
}

type MockDefinitionSpec struct {
	Protocol            string                 `json:"protocol" yaml:"protocol"  validate:"oneof=http grpc websocket socketio"`
	Method              string                 `json:"method" yaml:"method" validate:"required"`
	Path                string                 `json:"path" yaml:"path" validate:"required"`
	Consume             string                 `json:"consume,omitempty" yaml:"consume,omitempty"`
	Produce             string                 `json:"produce,omitempty" yaml:"produce,omitempty"`
	Parameters          []Parameter            `json:"parameters,omitempty" yaml:"parameters,omitempty"`
	Cases               []*MockCase            `json:"cases" yaml:"cases" validate:"required"`
	SocketConfig        *SocketConfig          `json:"socketConfig,omitempty" yaml:"socketConfig,omitempty"`
	NeedAuth            bool                   `json:"needAuth,omitempty" yaml:"needAuth,omitempty"`                       // 需要认证
	RequestSchemaRef    string                 `json:"requestSchemaRef" yaml:"requestSchemaRef"`                           // 请求数据schema
	ResponseSchemaRefs  map[int]ResponseSchema `json:"responseSchemaRefs" yaml:"responseSchemaRefs"`                       // 响应数据schema
	RequestDataValidate bool                   `json:"requestDataValidate,omitempty" yaml:"requestDataValidate,omitempty"` // 请求数据校验
}
type ResponseSchema struct {
	Message   string `json:"message,omitempty" yaml:"message,omitempty"` // 响应说明
	SchemaRef string `json:"schemaRef" yaml:"schemaRef"`                 // 关联的响应体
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
	Description string         `json:"description" yaml:"description"` //  步骤描述
	Condition   *MockCondition `json:"condition,omitempty" json:"condition,omitempty"`
	Produce     string         `json:"produce" yaml:"produce"` //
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

func (md MockDefinition) GetMockResponse(req Request) (res Response, err error) {
	for _, c := range md.Spec.Cases {
		res, err = c.getResponse(req, md.Spec.Produce)
		if err == nil {
			return res, err
		}
	}
	if err != nil {
		if md.Spec.Protocol == ProtocolHTTP {
			res.Code = http.StatusNotFound
		} else if md.Spec.Protocol == ProtocolGRPC {
			res.Code = NotFound
		}
		err = errors.New("mock definition no case condition match for request")
	}
	return res, err
}
func (md MockDefinition) GetLabelKeys() (keys []string) {
	for _, key := range md.Labels {
		keys = append(keys, key)
	}
	return
}

func (md *MockDefinition) Unique() string {
	return fmt.Sprintf("protocol: %s, method: %s path: %s", md.Spec.Protocol, md.Spec.Method, md.Spec.Path)
}
func (md *MockDefinition) Default() {
	if len(md.Kind) == 0 {
		md.Kind = Kind
	}
	if len(md.Version) == 0 {
		md.Version = Version
	}
	if md.Spec == nil {
		md.Spec = &MockDefinitionSpec{}
	}
	md.Spec.Protocol = strings.ToLower(md.Spec.Protocol)
	if len(md.Spec.Protocol) == 0 {
		md.Spec.Protocol = ProtocolHTTP
	}
	if md.Spec.Protocol == "ws" || md.Spec.Protocol == "wss" {
		md.Spec.Protocol = ProtocolWebSocket
	}
	if md.Spec.Protocol == ProtocolWebSocket {
		md.Spec.Method = http.MethodGet
	}
	if !strings.HasPrefix(md.Spec.Path, "/") {
		md.Spec.Path = "/" + md.Spec.Path
	}
	if md.Spec.Protocol == ProtocolGRPC {
		md.Spec.Method = http.MethodPost
	}
	if len(md.Spec.Consume) == 0 {
		md.Spec.Consume = MIME_JSON
	}
	if len(md.Spec.Produce) == 0 {
		md.Spec.Produce = MIME_JSON
	}
	for i, _ := range md.Spec.Cases {
		if len(md.Spec.Cases[i].Produce) == 0 {
			md.Spec.Cases[i].Produce = md.Spec.Produce
		}
		md.Spec.Cases[i].Default()
	}
	// 请求体
	reqRef := strings.TrimSpace(md.Spec.RequestSchemaRef)
	if len(reqRef) != 0 {
		if !strings.HasPrefix(reqRef, DefinitionRoot) {
			if strings.HasPrefix(reqRef, "/") {
				reqRef = reqRef[1:]
			}

			md.Spec.RequestSchemaRef = DefinitionRoot + reqRef
		}
	}
	// 响应
	for i, res := range md.Spec.ResponseSchemaRefs {
		resRef := strings.TrimSpace(res.SchemaRef)
		if !strings.HasPrefix(resRef, DefinitionRoot) {
			if strings.HasPrefix(resRef, "/") {
				resRef = resRef[1:]
			}
			res.SchemaRef = DefinitionRoot + resRef
			md.Spec.ResponseSchemaRefs[i] = res
		}
	}
}
func (mc *MockCase) Default() {
	if mc.Response != nil && mc.Response.Simple != nil {
		if mc.Response.Simple.Header == nil {
			mc.Response.Simple.Header = make(map[string]string)
		}
		if _, ok := mc.Response.Simple.Header["Content-Type"]; !ok {
			mc.Response.Simple.Header["Content-Type"] = mc.Produce
		}
	}
}
func (md *MockDefinition) Validator() (errs []error) {
	var valid *validator.Validate
	valid = validator.New()
	if e := valid.Struct(md); e != nil {
		errs = append(errs, e)
	}
	if md.Kind != Kind {
		errs = append(errs, fmt.Errorf("kind: %s is not %s", md.Kind, Kind))
		return
	}
	if len(md.Name) == 0 {
		errs = append(errs, errors.New("name is empty"))
	}
	if len(md.Spec.Method) == 0 {
		errs = append(errs, errors.New("method is empty"))
	}
	if len(md.Spec.Path) == 0 {
		errs = append(errs, errors.New("path is empty"))
	}
	if len(md.Spec.Cases) == 0 {
		errs = append(errs, errors.New("cases is empty"))
	}
	if md.Spec.Protocol == ProtocolGRPC {
		//todo trailer parameters
		for _, param := range md.Spec.Parameters {
			if param.In != "header" {
				errs = append(errs, fmt.Errorf("parameters only support header, param: %s value is: %s",
					param.Name, param.In))
			}
		}

	}
	for _, c := range md.Spec.Cases {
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
		if md.Spec.Protocol == ProtocolGRPC {
			if c.Response.Simple != nil && c.Response.Simple.Code > Unauthenticated {
				errs = append(errs, fmt.Errorf("grpc response code must less than: %d current is: %d",
					Unauthenticated, c.Response.Simple.Code))
			}
		}
		var prefix []string
		if md.Spec.Protocol == ProtocolGRPC {
			prefix = []string{ValueFromHeader, ValueFromHeader}
		} else if md.Spec.Protocol == ProtocolHTTP {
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
						md.Spec.Protocol, strings.Join(prefix, ";"), item.ValueFrom))
				}
				if _, ok := AssertFunctions[item.Operator]; !ok {
					errs = append(errs, fmt.Errorf("simple condition upsurpport operator: %s", item.Operator))
				}
			}
		}

	}
	return
}

func (mc MockCase) getResponse(req Request, produce string) (res Response, err error) {
	if len(mc.PreProcess) > 0 {
		err = mc.preProcess(req)
		if err != nil {
			return res, err
		}
	}
	if mc.Condition == nil || mc.Condition.Pass(req) ||
		(mc.Condition.Simple == nil && mc.Condition.Script == nil) {
		if mc.Response != nil {
			res, err = mc.Response.generate(req, produce)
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
