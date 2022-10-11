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
	"github.com/go-playground/validator/v10"
	"net/http"
	"strings"
)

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
	if def.Spec.Protocol == "ws" {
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
		for _, param := range def.Spec.Parameters {
			if param.Position != "header" {
				errs = append(errs, fmt.Errorf("parameters: %s only support header", param.Name))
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
