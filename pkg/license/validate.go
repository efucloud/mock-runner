package license

import (
	"bytes"
	"crypto/rsa"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/efucloud/common"
	li "github.com/efucloud/common/license"
	"github.com/efucloud/common/security"
	"github.com/efucloud/mock-runner/pkg/config"
	"github.com/efucloud/mock-runner/pkg/embeds"
	"io"
	"k8s.io/klog/v2"
	"net"
	"net/http"
	"strings"
	"time"
)

func Validate(username, address string) (err error) {
	var data []byte
	var publicKey *rsa.PublicKey
	publicKey, err = embeds.GetClientPublicPem()
	if err != nil {
		klog.Errorf("get client public key failed, err: %s", err.Error())
		return err
	}
	appInfo := li.GetMachineInformation(config.ApplicationName)

	appInfo.Commit = config.Commit
	appInfo.GoVersion = config.GoVersion
	appInfo.BuildDate = config.BuildDate
	extend := make(map[string]string)
	extend["id"] = common.NewSecureID(16)
	extend["user"] = username
	appInfo.Extend = extend
	data, err = json.Marshal(appInfo)
	if err != nil {
		klog.Errorf("json marshal data failed, err: %s", err.Error())
		return err
	}
	rsaSec := security.NewRsaSecurityFromRsaKey(publicKey, nil)
	data, err = rsaSec.Encrypt(data)
	if err != nil {
		klog.Errorf("client public key encrypt data failed, err: %s", err.Error())
		return err
	}
	var enData string
	address = strings.TrimRight(address, "/") + "/api/v1/public/validate"
	enData = base64.StdEncoding.EncodeToString(data)
	data, err = httpRequest(address, enData)
	if err != nil {
		klog.Errorf("send request to creative cloud failed, err: %s", err.Error())
		return err
	}
	deData, err := base64.StdEncoding.DecodeString(string(data))
	var privateKey *rsa.PrivateKey
	privateKey, err = embeds.GetCreativeCloudPrivatePem()
	if err != nil {
		klog.Errorf("get creative cloud private key failed, err: %s", err.Error())
		return err
	}
	rsaSecDe := security.NewRsaSecurityFromRsaKey(nil, privateKey)
	data, err = rsaSecDe.Decrypt([]byte(deData))
	if err != nil {
		klog.Errorf("decrypt creative cloud data failed, err: %s", err.Error())
		return err
	}
	var newInfo common.ApplicationInfo
	_ = json.Unmarshal(data, &newInfo)
	if newInfo.MachineID != appInfo.MachineID || newInfo.Developer != appInfo.Developer {
		err = fmt.Errorf("license validate failed")
	}
	return err
}

var transport = &http.Transport{
	DialContext: (&net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
	}).DialContext,
	MaxIdleConns:          100,
	IdleConnTimeout:       90 * time.Second,
	TLSHandshakeTimeout:   10 * time.Second,
	ExpectContinueTimeout: 3 * time.Second,
	TLSClientConfig: &tls.Config{
		InsecureSkipVerify: true,
	},
}

var DefaultHttpClient = &http.Client{
	Timeout:   time.Second * 30,
	Transport: transport,
}

func httpRequest(address, data string) (respData []byte, err error) {
	var (
		body bytes.Buffer
	)
	body.Write([]byte(data))
	req, err := http.NewRequest(http.MethodPost, address, &body)
	if err != nil {
		klog.Error(err)
		return nil, err
	}
	req.Header.Add("Content-Type", "application/json")
	resp, err := DefaultHttpClient.Do(req)
	if err != nil {
		klog.Error(err)

		return nil, err
	}
	defer resp.Body.Close()
	respData, err = io.ReadAll(resp.Body)
	return
}
