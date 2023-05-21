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
	"github.com/efucloud/mock-runner/pkg/spec"
)

type ConfigM struct {

	// Info provides metadata about the API
	Info *spec.Info `json:"info"`
	// 生成swagger的版本
	SwaggerVersion string `json:"swaggerVersion,omitempty" yaml:"swaggerVersion,omitempty"` //
	// create cloud服务器地址
	CreateCloud string `json:"createCloud,omitempty" yaml:"createCloud,omitempty"` //
	//连接create cloud的私钥
	ClientSecret string `json:"clientSecret,omitempty" yaml:"clientSecret,omitempty"` //
	// 认证配置
	AuthConfig *AuthConfig `json:"authConfig,omitempty" yaml:"authConfig,omitempty"`
}

func (cfg *ConfigM) Init() {
	if cfg.AuthConfig != nil && cfg.AuthConfig.OIDC != nil {
		cfg.AuthConfig.OIDC.Init()
	}
}

type AuthConfig struct {
	HiddenHeader bool    `json:"hiddenHeader" yaml:"hiddenHeader"`     // swagger页面显示请求头
	OIDC         *OIDC   `json:"oidc,omitempty" yaml:"oidc,omitempty"` // oidc配置
	Basics       []Basic `json:"basics" yaml:"basics"`                 //                    //
}
type Basic struct {
	Username string `json:"username" yaml:"username"` //
	Password string `json:"password" yaml:"password"` //
}
type OIDC struct {
	// 提供商的地址，如https://gitlab.com,在不配置Certificate的情况下，程序会根据https://gitlab.com/.well-known/openid-configuration获取token的公钥
	Issuer string `json:"issuer" yaml:"issuer"`
	// 应用的ClientID
	ClientID string `json:"clientId" yaml:"clientId"`
	// 应用的ClientSecret
	ClientSecret string `json:"clientSecret" yaml:"clientSecret"`
	// 跳转到认证的页面，如https://gitlab.com/oauth/authorize，该信息会返回给前端用于前端组成认证重定向地址
	AuthorizationEndpoint string `json:"authorizationEndpoint" yaml:"authorizationEndpoint"`
	// 认证完成后的重定向地址，用于接收返回的code，如gitlab认证成功后返回的code,state或者err信息,
	// 前后端分离模式下，该地址为前端地址，可由前端自行拼接
	RedirectURI string `json:"redirectUri" yaml:"redirectUri"`
	// 获取eauth Token的地址
	TokenEndpoint string `json:"tokenEndpoint" yaml:"tokenEndpoint"`
	// 获取用户信息的地址
	UserinfoEndPoint string `json:"userinfoEndPoint" yaml:"userinfoEndPoint"`
	// 提供商的ca信息，可以不提供，
	IssuerCA      string `json:"issuerCa" yaml:"issuerCa"`
	UsernameClaim string `json:"usernameClaim" yaml:"usernameClaim"` //
	GroupsClaim   string `json:"groupsClaim" yaml:"groupsClaim"`     //
	EmailClaim    string `json:"emailClaim" yaml:"emailClaim"`       //
	// token校验的公钥信息，若不配置，应用需要根据Issuer+/.well-known/openid-configuration去获取
	// 若以gitlab为例https://gitlab.com/.well-known/openid-configuration
	Certificate                string   `json:"certificate" yaml:"certificate"`
	Scopes                     []string `json:"scopes" yaml:"scopes"`
	AuthorizationHead          string   `json:"authorizationHead" yaml:"authorizationHead"`                   //
	SkipClientIDCheck          bool     `json:"skipClientIdCheck" yaml:"skipClientIdCheck"`                   //
	SkipExpiryCheck            bool     `json:"skipExpiryCheck" yaml:"skipExpiryCheck"`                       //
	SkipIssuerCheck            bool     `json:"skipIssuerCheck" yaml:"skipIssuerCheck"`                       //
	InsecureSkipSignatureCheck bool     `json:"insecureSkipSignatureCheck" yaml:"insecureSkipSignatureCheck"` //

}

func (o *OIDC) Init() {
	if len(o.AuthorizationHead) == 0 {
		o.AuthorizationHead = "Authorization"
	}
	if len(o.EmailClaim) == 0 {
		o.EmailClaim = "email"
	}
	if len(o.UsernameClaim) == 0 {
		o.UsernameClaim = "username"
	}
	if len(o.GroupsClaim) == 0 {
		o.GroupsClaim = "groups"
	}

}
