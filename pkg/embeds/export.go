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
	"crypto/rsa"
	"embed"
	"github.com/golang-jwt/jwt/v4"
	"io/fs"
	"k8s.io/klog/v2"
	"net/http"
)

//go:embed templates
var ProjectTemplate embed.FS

//go:embed swagger
var staticFiles embed.FS

//go:embed client-public.pem
var clientPublicPem embed.FS

//go:embed license-private.pem
var licensePrivatePem embed.FS

//go:embed creative-cloud-private.pem
var creativeCloudPrivatePem embed.FS

func GetClientPublicPem() (publicKey *rsa.PublicKey, err error) {
	var data []byte
	data, err = clientPublicPem.ReadFile("client-public.pem")
	if err != nil {
		return nil, err
	}
	publicKey, err = jwt.ParseRSAPublicKeyFromPEM(data)
	return
}

func GetLicensePrivatePem() (privateKey *rsa.PrivateKey, err error) {
	var data []byte
	data, err = licensePrivatePem.ReadFile("license-private.pem")
	if err != nil {
		return nil, err
	}
	privateKey, err = jwt.ParseRSAPrivateKeyFromPEM(data)
	return
}
func GetCreativeCloudPrivatePem() (privateKey *rsa.PrivateKey, err error) {
	var data []byte
	data, err = creativeCloudPrivatePem.ReadFile("creative-cloud-private.pem")
	if err != nil {
		return nil, err
	}
	privateKey, err = jwt.ParseRSAPrivateKeyFromPEM(data)
	return
}

func StaticFileSystem() http.FileSystem {

	fsys, err := fs.Sub(staticFiles, "swagger")
	if err != nil {
		klog.Fatal(err)
	}
	return http.FS(fsys)
}
