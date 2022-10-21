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
	"github.com/emicklei/go-restful/v3"
	"html/template"
	"k8s.io/klog/v2"
)

func (m *Server) startAdminServer(stopCh <-chan struct{}) {
	klog.Infof("will start admin sever, port: %d", m.Port)
	m.addAdminResource()
	err := m.adminServer.ListenAndServe()
	if err != nil {
		klog.Errorf("start http server filed, err: %s", err.Error())
	}
	<-stopCh
}
func (m *Server) addAdminResource() {
	adminRes{port: m.Port, path: m.Path}.AddAdminService(m.adminContainer)
}

func (m *Server) checkLicense() (err error) {
	return err
}

type adminRes struct {
	port int
	path string
}

func (a adminRes) AddAdminService(container *restful.Container) {
	ws := new(restful.WebService)
	ws.Route(ws.GET("/healthy").To(a.healthy))
	ws.Route(ws.GET("/swagger").To(a.swagger))
	ws.Route(ws.GET("").To(a.index))
	container.Add(ws)
}
func (a adminRes) index(req *restful.Request, resp *restful.Response) {
	indexHtml := `
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta http-equiv="X-UA-Compatible" content="IE=edge">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Mock Runner Admin</title>
</head>
<body>
  <h1>Mock Runner Admin Server</h1>
  <h2>Mock Case Path: {{.mockPath}}</h2>
  <div>
    <h2>mock admin server port is: {{.adminPort}}</h2>
  </div>
  <div>
    <h2>mock http server port is: {{.httpPort}}</h2>
  </div>
  <div>
    <h2>mock grpc server port is: {{.grpcPort}} </h2>
  </div>
</body>
</html>
`
	var temp *template.Template
	var err error
	temp, _ = template.New("t").Parse(indexHtml)
	params := make(map[string]interface{})
	params["adminPort"] = a.port
	params["httpPort"] = a.port + 1
	params["grpcPort"] = a.port + 2
	params["mockPath"] = a.path
	// 利用给定数据渲染模板(html页面)，并将结果写入w，返回给前端
	if err = temp.Execute(resp.ResponseWriter, params); err != nil {
		fmt.Println("读取渲染html页面失败，错误信息为:", err)
		return
	}
}
func (a adminRes) swagger(req *restful.Request, resp *restful.Response) {
	resp.Write([]byte("wait"))
}
func (a adminRes) healthy(req *restful.Request, resp *restful.Response) {
	resp.Write([]byte("ok"))
}
