package mock

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"encoding/base32"
	"encoding/pem"
	"errors"
	"fmt"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/efucloud/mock-runner/pkg/definitions"
	"github.com/emicklei/go-restful/v3"
	"github.com/golang-jwt/jwt/v4"
	"io"
	"k8s.io/klog/v2"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

var (
	oidcInitOnce sync.Once
	authVerifier *oidc.IDTokenVerifier
	authProvider *oidc.Provider
	jwtPublicKey *rsa.PublicKey
)

func FilterOIDCAuth(req *restful.Request, resp *restful.Response, chain *restful.FilterChain) {
	authCfg := definitions.MockConfig.AuthConfig
	var err error
	ctx := context.Background()
	if authCfg != nil {
		oidcCfg := authCfg.OIDC
		token := req.HeaderParameter(oidcCfg.AuthorizationHead)
		if oidcCfg != nil {
			token = token[7:]
			oidcInitOnce.Do(func() {
				if len(oidcCfg.Certificate) > 0 {
					klog.Info("get issuer token certificate")
					jwtPublicKey, err = jwt.ParseRSAPublicKeyFromPEM([]byte(oidcCfg.Certificate))
					if err != nil {
						resp.WriteHeader(http.StatusInternalServerError)
						klog.Errorf("parse oidc public key failed, err: %s", err.Error())
						resp.Write([]byte(err.Error()))
						return
					} else {
						klog.Info("load oidc public key success")
					}
					keySet := &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{jwtPublicKey}}
					authVerifier = oidc.NewVerifier(oidcCfg.Issuer, keySet, &oidc.Config{
						ClientID:                   oidcCfg.ClientID,
						SkipClientIDCheck:          oidcCfg.SkipClientIDCheck,
						SkipExpiryCheck:            oidcCfg.SkipExpiryCheck,
						SkipIssuerCheck:            oidcCfg.SkipIssuerCheck,
						Now:                        time.Now,
						InsecureSkipSignatureCheck: oidcCfg.InsecureSkipSignatureCheck,
					})
				} else {
					if len(oidcCfg.IssuerCA) > 0 && strings.HasPrefix(oidcCfg.Issuer, "https://") {
						client, er := newHTTPClientWithCA(oidcCfg.IssuerCA, true)
						if er != nil {
							resp.WriteHeader(http.StatusInternalServerError)
							klog.Errorf("create http client failed, err; %s", er.Error())
							resp.Write([]byte(err.Error()))
							return
						}
						ctx = oidc.ClientContext(context.Background(), client)
					}
					authProvider, err = oidc.NewProvider(ctx, oidcCfg.Issuer)
					if err != nil {
						klog.Errorf("failed to request provider %s, err: %s", oidcCfg.Issuer, err.Error())
						resp.WriteHeader(http.StatusInternalServerError)
						resp.Write([]byte(err.Error()))
						return
					}
					authVerifier = authProvider.Verifier(&oidc.Config{ClientID: oidcCfg.ClientID})
				}
			})
			redirecUrl := fmt.Sprintf("%s?response_type=%s&client_id=%s&redirect_uri=%s&scope=%s&state=%s",
				oidcCfg.Issuer,
				"code",
				oidcCfg.ClientID,
				oidcCfg.RedirectURI,
				strings.Join(oidcCfg.Scopes, "+"),
				newId,
			)
			//token 校验
			var userInfo map[string]interface{}
			if authVerifier != nil {
				tokenInfo, err := authVerifier.Verify(ctx, token)
				if err != nil {
					klog.Errorf("token validate failed: %v", err)
					http.Redirect(resp.ResponseWriter, req.Request, redirecUrl, http.StatusSeeOther)
					return
				}
				err = tokenInfo.Claims(&userInfo)
				if err != nil {
					klog.Errorf("token parse payload failed: %s", err.Error())
					http.Redirect(resp.ResponseWriter, req.Request, redirecUrl, http.StatusSeeOther)
					return
				}
			} else {
				klog.Errorf("can't validate token, you need config oidc info")
				http.Redirect(resp.ResponseWriter, req.Request, redirecUrl, http.StatusSeeOther)
				return
			}

			if v, ok := userInfo[oidcCfg.UsernameClaim]; ok {
				req.Request.Header.Set("username", fmt.Sprintf("%v", v))
			}
			if v, ok := userInfo[oidcCfg.EmailClaim]; ok {
				req.Request.Header.Set("email", fmt.Sprintf("%v", v))
			}
			if v, ok := userInfo[oidcCfg.GroupsClaim]; ok {
				req.Request.Header.Set("groups", fmt.Sprintf("%v", v))
			}
		}
	}
	chain.ProcessFilter(req, resp)
}

func FilterBasicAuth(req *restful.Request, resp *restful.Response, chain *restful.FilterChain) {
	authCfg := definitions.MockConfig.AuthConfig
	if authCfg != nil {
		basics := authCfg.Basics
		if len(basics) > 0 {
			username, password, ok := req.Request.BasicAuth()
			if !ok {
				resp.AddHeader("WWW-Authenticate", "Basic realm=Protected Area")
				_ = resp.WriteErrorString(401, "401: Not Authorized")
				return
			}
			authed := false
			for _, p := range basics {
				if username == p.Username && password == p.Password {
					authed = true
				}
			}
			if !authed {
				resp.AddHeader("WWW-Authenticate", "Basic realm=Protected Area")
				resp.WriteErrorString(401, "401: Not Authorized")
				return
			}

			req.Request.Header.Set("username", username)
		}
	}
	chain.ProcessFilter(req, resp)
}

func newHTTPClientWithCA(rootCA string, insecureSkipVerify bool) (client *http.Client, err error) {

	var block *pem.Block
	block, _ = pem.Decode([]byte(rootCA))
	if block == nil {
		err = errors.New("ca decode failed")
		return nil, err
	}
	// Only use PEM "CERTIFICATE" blocks without extra headers
	if block.Type != "CERTIFICATE" || len(block.Headers) != 0 {
		err = fmt.Errorf("ca decode failed, block type: %s is not CERTIFICATE", block.Type)
		return nil, err

	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		err = fmt.Errorf("ca decode failed, err: %s", err.Error())
		return nil, err
	}
	pool := x509.NewCertPool()
	pool.AddCert(cert)
	// Copied from http.DefaultTransport.
	tlsConfig := tls.Config{RootCAs: pool, InsecureSkipVerify: insecureSkipVerify}
	client = &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tlsConfig,
			Proxy:           http.ProxyFromEnvironment,
			DialContext: (&net.Dialer{
				Timeout:   30 * time.Second,
				KeepAlive: 30 * time.Second,
				DualStack: true,
			}).DialContext,
			MaxIdleConns:          100,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
		},
	}
	return client, err
}

// NewID returns a random string which can be used as an ID for objects.
func newId() string {
	return newSecureID(16)
}

var encoding = base32.NewEncoding("abcdefghijklmnopqrstuvwxyz234567")

func newSecureID(len int) string {
	buff := make([]byte, len) // random ID.
	if _, err := io.ReadFull(rand.Reader, buff); err != nil {
		panic(err)
	}
	// Avoid the identifier to begin with number and trim padding
	return string(buff[0]%26+'a') + strings.TrimRight(encoding.EncodeToString(buff[1:]), "=")
}
