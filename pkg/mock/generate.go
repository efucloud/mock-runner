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
	"fmt"
	"github.com/brianvoe/gofakeit/v6"
	"github.com/efucloud/mock-runner/pkg/definitions"
	"github.com/efucloud/mock-runner/pkg/spec"
	"github.com/go-jose/go-jose/v3/json"
	"github.com/lucasjones/reggen"
	"github.com/tidwall/sjson"
	"gopkg.in/yaml.v2"
	"k8s.io/klog/v2"
	"math/rand"
	"net/http"
	"os"
	"path"
	"reflect"
	"strconv"
	"strings"
	"time"
)

func Generate(project, filePath string) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		klog.Errorf("read swagger json file: %s failed, err: %s", filePath, err.Error())
		return
	}
	var swagger spec.Swagger
	err = json.Unmarshal(data, &swagger)
	if err != nil {
		klog.Errorf("unmarshal swagger json file failed, err: %s", err.Error())
		return
	}
	err = os.MkdirAll(project, os.ModePerm)
	if err != nil {
		klog.Errorf("create project: %s failed, err: %s", project, err.Error())
		return
	}
	// 生成项目框架，不自带任何模板示例
	Scaffold(project, true)
	//生成配置文件
	var config definitions.ConfigM
	config.Info = swagger.Info
	config.SwaggerVersion = swagger.Swagger
	data, _ = yaml.Marshal(config)
	err = os.WriteFile(path.Join(project, "config.yaml"), data, os.ModePerm)
	if err != nil {
		klog.Errorf("create config file: %s  failed, err: %s", path.Join(project, "config.yaml"), err.Error())
		return
	}
	schemaMap := make(map[string]spec.Schema)
	for key, schema := range swagger.Definitions {
		key = strings.TrimLeft(key, definitions.DefinitionRoot)
		key = strings.TrimLeft(key, "/")
		schData, _ := json.MarshalIndent(schema, "", "\t")
		_ = os.WriteFile(path.Join(project, "schemas", key+".json"), schData, os.ModePerm)
		schemaMap[key] = schema
	}
	for key, schema := range swagger.Definitions {
		example := generateExample(schema, schemaMap)
		if d, e := json.MarshalIndent(example, "", "\t"); e == nil {
			_ = os.WriteFile(path.Join(project, "datas", key+".json"), d, os.ModePerm)
		}
	}
	for apiPath, api := range swagger.Paths.Paths {
		//生成文件名
		name := apiPath
		if strings.HasPrefix(name, "/") {
			name = name[1:]
		}
		name = strings.ReplaceAll(name, "/", ".")

		filename := ""
		if api.Get != nil {
			filename = name + "_get.yaml"
			filename = path.Join(project, "mocks", filename)
			generateFile(filename, "get", apiPath, api.Get, swagger.Tags)
		}
		if api.Delete != nil {
			filename = name + "_delete.yaml"
			filename = path.Join(project, "mocks", filename)
			generateFile(filename, "delete", apiPath, api.Delete, swagger.Tags)
		}
		if api.Put != nil {
			filename = name + "_put.yaml"
			filename = path.Join(project, "mocks", filename)
			generateFile(filename, "put", apiPath, api.Put, swagger.Tags)
		}
		if api.Post != nil {
			filename = name + "_post.yaml"
			filename = path.Join(project, "mocks", filename)
			generateFile(filename, "post", apiPath, api.Post, swagger.Tags)
		}
		if api.Patch != nil {
			filename = name + "_patch.yaml"
			filename = path.Join(project, "mocks", filename)
			generateFile(filename, "patch", apiPath, api.Patch, swagger.Tags)
		}
		if api.Options != nil {
			filename = name + "_options.yaml"
			filename = path.Join(project, "mocks", filename)
			generateFile(filename, "options", apiPath, api.Options, swagger.Tags)
		}
		if api.Head != nil {
			filename = name + "_head.yaml"
			filename = path.Join(project, "mocks", filename)
			generateFile(filename, "head", apiPath, api.Head, swagger.Tags)
		}

	}
}
func generateFile(filename, method, apiPath string, operation *spec.Operation, tags []spec.Tag) {
	tagMap := make(map[string]string)
	for _, t := range tags {
		tagMap[t.Name] = t.Description
	}
	labels := make(map[string]string)
	for _, t := range operation.Tags {
		if v, ok := tagMap[t]; ok {
			labels[t] = v
		}
	}
	var def definitions.MockDefinition
	def.Kind = definitions.Kind
	def.Version = definitions.Version
	def.Metadata = definitions.Metadata{
		Name:        operation.Summary,
		Description: operation.Description,
		Labels:      labels,
	}
	def.Spec = &definitions.MockDefinitionSpec{
		Protocol: definitions.ProtocolHTTP,
		Method:   method,
		Path:     apiPath,
	}
	if len(operation.Consumes) > 0 {
		def.Spec.Consume = operation.Consumes[0]
	}
	if len(operation.Produces) > 0 {
		def.Spec.Produce = operation.Produces[0]
	}
	for _, param := range operation.Parameters {
		var mp definitions.Parameter
		if param.Name == "Authorization" {
			def.Spec.NeedAuth = true
		}
		if param.In == "body" {
			def.Spec.RequestDataValidate = true
			if len(param.Schema.Ref.String()) > 0 {
				reqRef := param.Schema.Ref.String()
				reqRef = strings.TrimLeft(strings.TrimLeft(reqRef, definitions.DefinitionRoot), "/")
				def.Spec.RequestSchemaRef = reqRef
			}
			continue
		}
		mp.In = param.In
		mp.Format = param.Format
		mp.Default = param.Default
		mp.Name = param.Name
		mp.Description = param.Description
		mp.Type = param.Type
		mp.Required = param.Required
		def.Spec.Parameters = append(def.Spec.Parameters, mp)
	}
	resRefMaps := make(map[int]definitions.ResponseSchema)
	var okCase *definitions.MockCase
	if operation.Responses != nil {
		for code, res := range operation.Responses.StatusCodeResponses {
			resRef := ""
			content := ""
			if res.Schema != nil {
				resRef = res.Schema.Ref.String()
				resRef = strings.TrimLeft(strings.TrimLeft(resRef, definitions.DefinitionRoot), "/")
				resRefMaps[code] = definitions.ResponseSchema{SchemaRef: resRef, Message: res.Description}
				resRef += ".json"
			}
			if len(resRef) <= len(".json") {
				content = "need add"
			}
			klog.Info(resRef)
			var caseItem definitions.MockCase
			caseItem.Name = res.Description
			caseItem.Response = &definitions.MockResponse{
				Simple: &definitions.SimpleResponse{
					Code: code,
					Body: &definitions.SimpleResponseBody{
						ContentFromFile: resRef,
						Content:         content,
					},
				},
			}
			if code == http.StatusOK {
				okCase = &caseItem
				continue
			}
			def.Spec.Cases = append(def.Spec.Cases, &caseItem)
		}
		if okCase != nil {
			cases := def.Spec.Cases
			def.Spec.Cases = append([]*definitions.MockCase{okCase}, cases...)
		}
	}
	if len(def.Spec.Cases) == 0 {
		var caseItem definitions.MockCase
		caseItem.Name = "默认响应"
		caseItem.Response = &definitions.MockResponse{
			Simple: &definitions.SimpleResponse{
				Code: http.StatusOK,
				Body: &definitions.SimpleResponseBody{Content: "请自行修改"},
			},
		}
		def.Spec.Cases = append(def.Spec.Cases, &caseItem)
	}
	def.Spec.ResponseSchemaRefs = resRefMaps
	data, _ := yaml.Marshal(def)
	_ = os.WriteFile(filename, data, os.ModePerm)
}
func generateExample(s spec.Schema, schemaMap map[string]spec.Schema) (example interface{}) {
	result := "{}"
	for key, props := range s.Properties {
		var value interface{}

		if props.Ref.String() != "" {
			refKey := strings.TrimLeft(props.Ref.String(), definitions.DefinitionRoot)
			klog.Info("definitions: ", refKey)
			value = generateExample(schemaMap[refKey], schemaMap)
		} else {
			if props.Type.Contains("integer") {
				value = rand.Intn(100)
			}
			if props.Type.Contains("string") && props.Format == "date-time" {
				value = time.Now().Local().String()
			}
			if len(props.Enum) > 0 {
				value = props.Enum[rand.Intn(len(props.Enum))]
				if props.Type.Contains("integer") {
					if reflect.TypeOf(value).Kind() == reflect.String {
						value, _ = strconv.Atoi(value.(string))
					}
				}
			}
			if value == nil && len(props.Pattern) > 0 {
				value, _ = reggen.NewGenerator(props.Pattern)
			}
			if value == nil && props.Default != nil {
				value = props.Default
			}
			if value == nil && props.Type.Contains("string") {
				value = randString[rand.Intn(len(randString))]
			}
			if props.Type.Contains("array") {
				if props.Items != nil && props.Items.Schema != nil {
					if props.Items.Schema.Type.Contains("string") {
						value = randString[:rand.Intn(len(randString))]
					} else if props.Items.Schema.Type.Contains("integer") {
						var data []int
						cnt := rand.Intn(10)
						for i := 0; i < cnt; i++ {
							data = append(data, rand.Intn(i+2))
						}
						value = data
					} else if props.Items.Schema.Type.Contains("object") {
						if props.AdditionalProperties != nil &&
							props.AdditionalProperties.Schema != nil &&
							props.AdditionalProperties.Schema.Type.Contains("string") {
							maps := make(map[string]interface{})
							cnt := rand.Intn(10)
							for i := 0; i < cnt; i++ {
								maps[fmt.Sprintf("key%d", i)] = randString[rand.Intn(len(randString))]
							}
							value = maps
						}
					} else if len(props.Items.Schema.Ref.String()) > 0 {
						k := strings.TrimLeft(props.Items.Schema.Ref.String(), definitions.DefinitionRoot)
						value = []interface{}{generateExample(schemaMap[k], schemaMap)}
					}
				}
			}
			if props.Type.Contains("object") {
				if props.AdditionalProperties != nil &&
					props.AdditionalProperties.Schema != nil &&
					props.AdditionalProperties.Schema.Type.Contains("string") {
					maps := make(map[string]interface{})
					cnt := rand.Intn(10)
					for i := 0; i < cnt; i++ {
						maps[gofakeit.NounCollectivePeople()] = randString[rand.Intn(len(randString))]
					}
					value = maps
				}
			}
		}
		result, _ = sjson.Set(result, key, value)
	}
	_ = json.Unmarshal([]byte(result), &example)
	return example
}

var randString = []string{"各位都是大爷", "白富美", "高富帅", "屌丝逆袭", "青蛙变丸子", "极乐净土"}
