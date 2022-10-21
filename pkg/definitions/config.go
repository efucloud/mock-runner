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
	"k8s.io/kube-openapi/pkg/validation/spec"
)

type Config struct {
	// Version represents the semantic version number of the OpenAPI Specification that this document uses
	Version string `json:"openapi"`
	// Info provides metadata about the API
	Info *spec.Info `json:"info"`
	// 生成swagger的版本
	SwaggerVersion string `json:"swaggerVersion" yaml:"swaggerVersion"`
	// create cloud服务器地址
	CreateCloud string `json:"createCloud" yaml:"createCloud"`
	//连接create cloud的私钥
	ClientSecret string `json:"clientSecret" yaml:"clientSecret"`
}
