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

type TypeMeta struct {
	Version string `json:"version" yaml:"version" validate:"oneof=v1"`
	Kind    string `json:"kind" yaml:"kind" validate:"oneof=APIDefinition"`
}
type Metadata struct {
	Name        string            `json:"name" yaml:"name" hcl:"name,label" validate:"required"`
	Labels      map[string]string `json:"labels,omitempty" yaml:"labels,omitempty" hcl:"labels,optional"`
	Annotations map[string]string `json:"annotations,omitempty" yaml:"annotations,omitempty" hcl:"annotations,optional"`
	Description string            `json:"description,omitempty" yaml:"description,omitempty" hcl:"description,optional"`
	Request     interface{}       `json:"request,omitempty" yaml:"request,omitempty" hcl:"request,optional"`
	// responses key is http status code
	Responses map[int]interface{} `json:"responses,omitempty" yaml:"responses,omitempty" hcl:"responses,optional"`
}
type MockDefinition struct {
	TypeMeta `json:",inline" yaml:",inline" hcl:"typeMeta,block"`
	Metadata `json:"metadata" yaml:"metadata" hcl:"metadata,block"`
	Spec     *MockDefinitionSpec `json:"spec" yaml:"spec" hcl:"spec,block" validate:"required"`
}

type MockDefinitionSpec struct {
	Protocol   string          `json:"protocol" yaml:"protocol"  validate:"oneof=http grpc mqtt websocket"`
	Method     string          `json:"method" yaml:"method" validate:"required"`
	Path       string          `json:"path" yaml:"path" validate:"required"`
	Consumes   []string        `json:"consumes,omitempty" yaml:"consumes,omitempty" hcl:"consumes,optional"`
	Produces   []string        `json:"produces,omitempty" yaml:"produces,omitempty" hcl:"produces,optional"`
	Parameters []MockParameter `json:"parameters,omitempty" yaml:"parameters,omitempty" hcl:"parameters,optional"`
	Cases      []*MockCase     `json:"cases" yaml:"cases" validate:"required" hcl:"cases,block"`
}
type MockParameter struct {
	Position     string      `json:"position" yaml:"position"  validate:"oneof=query path head"`
	Name         string      `json:"name,omitempty" yaml:"name" validate:"required"`
	Description  string      `json:"description,omitempty" yaml:"description" validate:"required"`
	DefaultValue interface{} `json:"defaultValue,omitempty" yaml:"defaultValue,omitempty" hcl:"defaultValue,optional"`
	Type         string      `json:"type,omitempty" yaml:"type" validate:"oneof=string number bool"`
	Required     bool        `json:"required,omitempty" yaml:"required" hcl:"required"`
}
