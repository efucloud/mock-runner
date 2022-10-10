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

package embeds

import (
	"embed"
	"io/fs"
	"k8s.io/klog/v2"
	"net/http"
	"sync"
)

//go:embed templates
var ProjectTemplate embed.FS

//go:embed swagger
var staticFiles embed.FS

//go:embed mock.js
var MockJs embed.FS

func StaticFileSystem() http.FileSystem {

	fsys, err := fs.Sub(staticFiles, "swagger")
	if err != nil {
		klog.Fatal(err)
	}
	return http.FS(fsys)
}

var on sync.Once
var mockData string

func GetMockJs() string {
	on.Do(func() {
		data, err := MockJs.ReadFile("mock.js")
		if err != nil {
			klog.Errorf("read mock.js failed, err: %s", err.Error())
			mockData = ""
		}
		mockData = string(data)
	})
	return mockData
}
