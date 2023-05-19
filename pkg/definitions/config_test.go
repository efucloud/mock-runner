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
	"gopkg.in/yaml.v2"
	"io/ioutil"
	"k8s.io/kube-openapi/pkg/validation/spec"
	"os"
	"testing"
)

func TestConfig(t *testing.T) {
	config := ConfigM{
		SwaggerVersion: "2.0",
		Info: &spec.Info{
			InfoProps: spec.InfoProps{
				Description: "this is mock server demo description",
				Title:       "mock server title",
				Version:     "1.1.0",
				License: &spec.License{
					Name: "MIT",
					URL:  "http://efucloud.com",
				},
				Contact: &spec.ContactInfo{
					URL: "efucloud.com",
				},
			},
		},
		AuthConfig: &AuthConfig{
			OIDC: &OIDC{
				Issuer:                "http://127.0.0.1:5556/dex",
				ClientID:              "example-app",
				ClientSecret:          "ZXhhbXBsZS1hcHAtc2VjcmV0",
				AuthorizationEndpoint: "",
				RedirectURI:           "",
				TokenEndpoint:         "",
				UserinfoEndPoint:      "",
				IssuerCA:              "",
				UsernameClaim:         "",
				GroupsClaim:           "",
				EmailClaim:            "",
				Certificate:           "",
				Scopes:                nil,
				AuthorizationHead:     "",
			},
			Basics: []Basic{
				{
					Username: "admin",
					Password: "password",
				},
			},
		},
	}

	data, err := yaml.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	err = ioutil.WriteFile("../embeds/templates/config.yaml", data, os.ModePerm)
	if err != nil {
		t.Error(err)
	}

}
