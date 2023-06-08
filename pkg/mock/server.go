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
	"context"
	"fmt"
	"github.com/denisbrodbeck/machineid"
	"github.com/efucloud/mock-runner/pkg/config"
	"github.com/efucloud/mock-runner/pkg/definitions"
	"github.com/efucloud/mock-runner/pkg/embeds"
	"github.com/efucloud/mock-runner/pkg/restfulspec"
	"github.com/efucloud/mock-runner/pkg/spec"
	"github.com/efucloud/mock-runner/pkg/utils"
	"github.com/emicklei/go-restful/v3"
	"github.com/fsnotify/fsnotify"
	"google.golang.org/grpc"
	"gopkg.in/yaml.v2"
	"io/fs"
	"io/ioutil"
	"k8s.io/klog/v2"
	"net/http"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Server struct {
	Port              int
	ProjectPath       string
	MeterBoardAddress string
	Config            definitions.ConfigM
	SerialNumber      string
	lock              sync.Mutex
	Container         *restful.Container
	adminContainer    *restful.Container
	StaticHandler     http.Handler
	WebService        *restful.WebService
	httpServer        *http.Server
	adminServer       *http.Server
	grpcServer        *grpc.Server
	watcher           *fsnotify.Watcher
	GRPCMethods       sync.Map
	EnableGRPC        bool // 是否开启grpc
	Apis              map[string]string
	Labels            map[string]string
	Mocks             map[string]definitions.MockDefinition
	Definitions       map[string]spec.Schema
}

func NewServer(projectPath, meterBoardAddress string, port int, watch bool) *Server {
	s := &Server{
		Port:              port,
		ProjectPath:       projectPath,
		MeterBoardAddress: meterBoardAddress,
		Config:            definitions.ConfigM{},
		Mocks:             make(map[string]definitions.MockDefinition),
		Definitions:       make(map[string]spec.Schema),
	}

	var err error
	s.SerialNumber, err = machineid.ProtectedID("mock-runner")
	if err != nil {
		klog.Fatal(err)
	}
	if watch {
		klog.Infof("app will watch file change and reload")
		s.watcher, _ = fsnotify.NewWatcher()
	}
	return s
}
func (m *Server) reset() {
	m.Mocks = make(map[string]definitions.MockDefinition)
	m.Definitions = make(map[string]spec.Schema)
	m.Apis = make(map[string]string)
	m.Labels = make(map[string]string)
	// watcher will recreate when reload
	if m.watcher != nil {
		_ = m.watcher.Close()
		m.watcher, _ = fsnotify.NewWatcher()
	}
	if m.httpServer != nil {
		err := m.httpServer.Shutdown(context.TODO())
		if err != nil {
			klog.Errorf("shutdown old server failed, err: %s", err.Error())
		} else {
			klog.Infof("shutdown old server success")
		}
	}
	if m.grpcServer != nil {
		m.grpcServer.GracefulStop()
	}
	restful.DefaultRequestContentType(restful.MIME_JSON)
	restful.DefaultResponseContentType(restful.MIME_JSON)
	m.Container = restful.NewContainer()
	m.Container.Filter(m.Container.OPTIONSFilter)
	m.Container.Router(restful.CurlyRouter{})
	cors := restful.CrossOriginResourceSharing{
		ExposeHeaders:  []string{".*"},
		AllowedHeaders: []string{"Content-Type", "Accept", ".*"},
		AllowedMethods: []string{"GET", "POST", "DELETE", "PUT", "PATCH"},
		CookiesAllowed: true,
		Container:      m.Container}
	m.Container.Filter(cors.Filter)
	m.WebService = new(restful.WebService)
	m.httpServer = new(http.Server)
	m.httpServer.Addr = fmt.Sprintf(":%d", m.Port+1)
	m.httpServer.Handler = m.Container
	klog.V(4).Infof("server reset success")
}
func (m *Server) Start(stopCh <-chan struct{}) {
	//todo 注册
	m.adminServer = new(http.Server)
	m.adminServer.Addr = fmt.Sprintf(":%d", m.Port)
	m.adminContainer = restful.NewContainer()
	m.adminServer.Handler = m.adminContainer
	err := m.checkLicense()
	if err != nil {
		klog.Fatal(err)
	}
	m.reset()
	if m.watcher != nil {
		go func() {
			m.startWatcher(stopCh)
		}()
	}
	m.load()
	go m.startHttpServer(stopCh)
	if m.EnableGRPC {
		go m.startGrpcServer(stopCh)
	}
	go m.startAdminServer(stopCh)
	klog.Infof("mock server started")
	<-stopCh
}

func (m *Server) startWatcher(stopCh <-chan struct{}) {
	if m.watcher == nil {
		klog.Warningf("watcher is empty, may init failed")
		return
	}
	filepath.Walk(m.ProjectPath, func(p string, info fs.FileInfo, err error) error {
		err = m.watcher.Add(p)
		if err != nil {
			klog.Errorf("watch %s failed, err: %s", p, err)
		} else {
			klog.V(4).Infof("watch %s success", p)
		}
		return err
	})
	for {
		select {
		case event, ok := <-m.watcher.Events:
			if ok {
				klog.Infof("event: %s, will trigger server reload all data after 5 second", event.String())
				time.Sleep(5 * time.Second)
				m.Start(stopCh)
			}
		case err, ok := <-m.watcher.Errors:
			if ok {
				klog.Errorf("watch %s err: %s", m.ProjectPath, err.Error())
				return
			}
		}
	}

}

func (m *Server) load() {
	m.loadConfig()
	m.loadDatas()
	m.loadJavaScripts()
	m.loadProtos()
	m.loadStatic()
	m.loadMocks()
	m.loadSchemas()
	m.swagger()

}
func (m *Server) loadConfig() {
	data, err := ioutil.ReadFile(path.Join(m.ProjectPath, "config.yaml"))
	if err != nil {
		klog.Errorf("load config.yaml failed, err: %s", err.Error())
		return
	}

	err = yaml.Unmarshal(data, &definitions.MockConfig)
	if err != nil {
		klog.Errorf("Unmarshal config.yaml failed, err: %s", err.Error())
		return
	}
	m.Config = definitions.MockConfig
	m.Config.Init()

}
func (m *Server) swagger() {
	c := restfulspec.Config{
		WebServices: []*restful.WebService{m.WebService}, // you control what services are visible
		APIPath:     "/apidocs.json",
		PostBuildSwaggerObjectHandler: func(s *spec.Swagger) {
			m.enrichSwaggerObject(s)
		},
		Definitions: m.Definitions,
	}
	configM = &c
	securities := make(map[string]*spec.SecurityScheme)
	if m.Config.AuthConfig != nil {
		if m.Config.AuthConfig.OIDC != nil {
			oidcCfg := m.Config.AuthConfig.OIDC
			var security spec.SecurityScheme
			security.Name = "OIDC"
			security.AuthorizationURL = oidcCfg.AuthorizationEndpoint
			for _, s := range oidcCfg.Scopes {
				security.Scopes[s] = s
			}
			security.Flow = "authorizationCode"
			security.Type = "oauth2"
			securities[security.Name] = &security
		}
		if len(m.Config.AuthConfig.Basics) > 0 {
			var security spec.SecurityScheme
			security.Name = "basic"
			security.Type = "basic"
			security.In = "header"
			securities[security.Name] = &security
		}
	}
	securitiesM = securities
	m.Container.Add(restfulspec.NewOpenAPIService(c, securities))

	m.Container.Handle("/swagger/", http.StripPrefix("/swagger/", http.FileServer(embeds.StaticFileSystem())))

}
func (m *Server) enrichSwaggerObject(swo *spec.Swagger) {
	info := m.Config.Info
	if info != nil {
		swo.Info = &spec.Info{
			InfoProps: spec.InfoProps{
				Title:       info.Title,
				Description: info.Description,
				Version:     info.Version,
			},
		}
		if info.Contact != nil {
			swo.Info.Contact = &spec.ContactInfo{
				ContactInfoProps: spec.ContactInfoProps{
					Name:  info.Contact.Name,
					Email: info.Contact.Email,
					URL:   info.Contact.URL,
				},
			}
		}
		if info.License != nil {
			swo.Info.License = &spec.License{
				LicenseProps: spec.LicenseProps{
					Name: info.License.Name,
					URL:  info.License.URL,
				},
			}
		}
	}
	swo.Tags = []spec.Tag{}
	for k, v := range m.Labels {
		props := spec.TagProps{Description: fmt.Sprintf("%s(%s)", v, k)}
		swo.Tags = append(swo.Tags, spec.Tag{TagProps: props})
	}
}

func (m *Server) loadDatas() {
	p := path.Join(m.ProjectPath, DataPath)
	klog.V(4).Infof("ready to load mock data from path: %s", p)
	datas := utils.LoadDirFileData(p)
	for k, v := range datas {
		config.MockData.Store(k, string(v))
		// for windows
		config.MockData.Store(strings.ReplaceAll(k, "\\", "/"), string(v))
	}
	klog.V(4).Infof("end to load mock data from path: %s", p)

}

func (m *Server) loadJavaScripts() {
	p := path.Join(m.ProjectPath, JavaScriptPath)
	klog.V(4).Infof("ready to load javascript data from path: %s", p)
	datas := utils.LoadDirFileData(p)
	for k, v := range datas {
		if strings.HasSuffix(k, ".js") || strings.HasSuffix(k, ".js.map") {
			k = strings.ReplaceAll(k, "\\", "/")
			config.JavaScripts.Store(k, string(v))
		}
	}
	klog.V(4).Infof("end to load javascript data from path: %s", p)

}
