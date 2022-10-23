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

type Schemas struct {
	Ref        string              `json:"ref,omitempty" json:"ref,omitempty"`
	Properties map[string]Property `json:"properties" yaml:"properties" validate:"required"`
}

type Property struct {
	Description  string        `json:"description,omitempty" yaml:"description,omitempty" validate:"required"`
	Type         string        `json:"type,omitempty" yaml:"type,omitempty" validate:"oneof=string number object array"`
	Format       string        `json:"format,omitempty" yaml:"format,omitempty"`
	DefaultValue interface{}   `json:"defaultValue,omitempty" yaml:"defaultValue,omitempty"`
	Enum         []interface{} `json:"enum,omitempty" yaml:"enum,omitempty"`
	Pattern      string        `json:"pattern,omitempty" yaml:"pattern,omitempty"`
	Ref          string        `json:"ref,omitempty" yaml:"ref,omitempty"`
}
