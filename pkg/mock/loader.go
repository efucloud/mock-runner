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
	"github.com/efucloud/mock-runner/pkg/definitions"
	"github.com/efucloud/mock-runner/pkg/spec"
	"github.com/efucloud/mock-runner/pkg/utils"
	yaml2 "github.com/ghodss/yaml"
	"github.com/hashicorp/go-multierror"
	"gopkg.in/yaml.v3"
	"k8s.io/klog/v2"
	"path"
	"path/filepath"
	"strings"
)

func (m *Server) loadSchemas() {
	klog.V(4).Infof("ready to load mock api schemas from: %s", m.ProjectPath)
	schemas := utils.LoadDirFileData(path.Join(m.ProjectPath, SchemasPath))

	for name, data := range schemas {
		var (
			schema spec.SchemaProps
			err    error
		)
		fileName := ""
		switch suffix := strings.ToLower(filepath.Ext(name)); suffix {
		case ".json":
			fileName = name[:len(name)-len(".json")]
		case ".yaml":
			fileName = name[:len(name)-len(".yaml")]
			data, err = yaml2.YAMLToJSON(data)
			if err != nil {
				klog.Errorf("%s yaml to json failed, err: %s", name, err.Error())
				continue
			}
		case ".yml":
			fileName = name[:len(name)-len(".yml")]
			data, err = yaml2.YAMLToJSON(data)
			if err != nil {
				klog.Errorf("%s yaml to json failed, err: %s", name, err.Error())
				continue
			}
		default:
			continue
		}
		err = json.Unmarshal(data, &schema)
		if err != nil {
			klog.Errorf("json unmarshal: %s failed, err: %s", name, err.Error())
			continue
		}
		schema.DefaultValue()
		// 组装
		var sch spec.Schema
		sch.SchemaProps = schema
		m.Definitions[fileName] = sch
	}

}
func (m *Server) loadMocks() {
	klog.V(4).Infof("ready to load definitions from: %s", m.ProjectPath)
	mocks := utils.LoadDirFileData(path.Join(m.ProjectPath, MocksPath))
	for mockPath, data := range mocks {
		var (
			mockDef definitions.MockDefinition
			err     error
		)
		switch suffix := strings.ToLower(filepath.Ext(mockPath)); suffix {
		case ".json":
			err = json.Unmarshal(data, &mockDef)
			if err != nil {
				klog.Errorf("json unmarshal: %s failed, err: %s", mockPath, err.Error())
				continue
			}
		case ".yaml", ".yml":
			err = yaml.Unmarshal(data, &mockDef)
			if err != nil {
				klog.Errorf("yaml unmarshal: %s failed, err: %s", mockPath, err.Error())
				continue
			}
		case ".md":
			continue
		default:
			klog.Warningf("unsupported format: %s for file: %s", suffix, mockPath)
			continue
		}
		mockDef.Default()
		errs := mockDef.Validator()
		if len(errs) > 0 {
			klog.Errorf("%s validator failed, information: %s", mockPath, multierror.Append(err, errs...))
			continue
		}
		switch mockDef.Spec.Protocol {
		case definitions.ProtocolGRPC:
			m.loadGrpc(mockDef)
			// change protocol add to http server
			mockDef.Spec.Protocol = definitions.ProtocolHTTP
			m.loadHttp(mockPath, mockDef)
		case definitions.ProtocolHTTP,
			definitions.ProtocolWebSocket,
			definitions.ProtocolSocketIO:
			m.loadHttp(mockPath, mockDef)
		default:
			klog.Errorf("unknown protocol: %s for: %s", mockDef.Spec.Protocol, mockPath)
		}
	}
	m.Container.Add(m.WebService)
}
