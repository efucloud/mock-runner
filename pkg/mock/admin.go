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
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/efucloud/common"
	"github.com/efucloud/mock-runner/pkg/restfulspec"
	"github.com/efucloud/mock-runner/pkg/spec"
	"github.com/emicklei/go-restful/v3"
	"html/template"
	"k8s.io/klog/v2"
	"mime/multipart"
	"net/http"
	"path"
	"strings"
)

var (
	configM     *restfulspec.Config
	securitiesM map[string]*spec.SecurityScheme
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
	adminRes{
		port:              m.Port,
		path:              m.ProjectPath,
		meterBoardAddress: m.MeterBoardAddress,
	}.AddAdminService(m.adminContainer)
}

func (m *Server) checkLicense() (err error) {
	return err
}

type adminRes struct {
	port              int
	path              string
	meterBoardAddress string
}

func (a adminRes) AddAdminService(container *restful.Container) {
	ws := new(restful.WebService)
	ws.Route(ws.GET("/healthy").To(a.healthy))
	ws.Route(ws.GET("/swagger-register").To(a.swaggerRegister))
	ws.Route(ws.GET("/").To(a.index))
	container.Add(ws)
}
func (a adminRes) swaggerRegister(req *restful.Request, resp *restful.Response) {
	accept := req.HeaderParameter("Accept-Language")
	if len(accept) > 0 {
		accept = strings.ToLower(accept[:2])
	}
	if configM == nil || securitiesM == nil {
		if accept == common.I18nZH {
			resp.Write([]byte("服务初始化未完成，暂不能生成swagger文档信息"))
			return
		}
		resp.Write([]byte("Service initialization not completed, unable to generate swagger document information"))
		return
	}
	swagger := restfulspec.NewOpenAPISwagger(*configM, securitiesM)
	data, _ := json.Marshal(swagger)
	filename := path.Join(swagger.Info.Version, "swagger.json")

	// 上传文件到minio
	buf := new(bytes.Buffer)
	w := multipart.NewWriter(buf)
	klog.Infof("upload file name: %s", filename)
	fw, err := w.CreateFormFile("file", filename)
	if err != nil {
		resp.Write([]byte(fmt.Sprintf("create form file failed, err: %s", err.Error())))
		return
	}
	fw.Write(data)
	filename = strings.TrimPrefix(filename, "/")
	filename = strings.TrimPrefix(filename, `\`)
	// Important if you do not close the multipart writer you will not have a
	// terminating boundry
	w.Close()
	request, err := http.NewRequest(http.MethodPost, a.meterBoardAddress+filename, buf)
	if err != nil {
		resp.Write([]byte(fmt.Sprintf("create upload file request failed, err: %s", err.Error())))
		return
	}
	request.Header.Set("Content-Type", w.FormDataContentType())
	var client http.Client
	_, err = client.Do(request)
	if err != nil {
		resp.Write([]byte(fmt.Sprintf("send upload file request failed, err: %s", err.Error())))
		return
	} else {
		resp.Write([]byte(fmt.Sprintf("upload: %s success", filename)))

	}
}
func (a adminRes) healthy(req *restful.Request, resp *restful.Response) {
	resp.Write([]byte("ok"))
}

func (a adminRes) index(req *restful.Request, resp *restful.Response) {
	accept := req.HeaderParameter("Accept-Language")
	if len(accept) > 0 {
		accept = strings.ToLower(accept[:2])
	}
	indexEnHtml := `
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta http-equiv="X-UA-Compatible" content="IE=edge">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Mock Runner Admin Web</title>
</head>
<body>
  <h1>Mock Runner Admin Web</h1>
  <h2>Mock Case ProjectPath: {{.mockPath}}</h2>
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
	indexZhHtml := `
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta http-equiv="X-UA-Compatible" content="IE=edge">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Mock Runner管理页面<</title>
</head>
<body>
  <h1>Mock Runner管理页面</h1>
<div>
    <h2>Mock Runner的Swagger数据添加到Meter Board</h2>
    <h3>会根据swagger数据中的版本信息建立对象<h3> <a href="/swagger-register">点击自动添加</a>
  </div>
  <h2>Mock Runner用例路径: {{.mockPath}}</h2>
  <div>
    <h2>Mock Runner管理端口: {{.adminPort}}</h2>
  </div>
  <div>
    <h2>Mock Runner模拟HTTP服务端口: {{.httpPort}}</h2>
  </div>
  <div>
    <h2>Mock Runner模拟GRPC服务端口: {{.grpcPort}} </h2>
  </div>
</body>
</html>
`
	index := indexEnHtml
	if accept == common.I18nZH {
		index = indexZhHtml
	}
	var temp *template.Template
	var err error
	temp, _ = template.New("t").Parse(index)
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
