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
	"fmt"
	"github.com/efucloud/mock-runner/pkg/definitions"
	"github.com/golang/protobuf/jsonpb"
	"github.com/jhump/protoreflect/desc"
	"github.com/jhump/protoreflect/desc/protoparse"
	"github.com/jhump/protoreflect/dynamic"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"io/fs"
	"k8s.io/klog/v2"
	"net"
	"net/http"
	"path"
	"path/filepath"
)

func (m *Server) startGrpcServer(stopCh <-chan struct{}) {
	klog.Infof("will start grpc mock sever, port: %d", m.Port+2)
	m.grpcServer = grpc.NewServer(grpc.UnknownServiceHandler(m.handleStream))
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", m.Port+2))
	if err != nil {
		klog.Errorf("failed start grpc server: %s", err.Error())
	}
	m.grpcServer.Serve(listener)
	<-stopCh
	klog.Info("graceful stop grpc server")
	m.grpcServer.GracefulStop()
}
func (m *Server) handleStream(srv interface{}, stream grpc.ServerStream) error {
	fullMethodName, ok := grpc.MethodFromServerStream(stream)
	if !ok {
		return status.Errorf(codes.Internal, "lowLevelServerStream not exists in context")
	}
	md, _ := metadata.FromIncomingContext(stream.Context())
	klog.V(4).Infof("path: %s, metadata: %+v", fullMethodName, md)
	method, ok := m.GetMethod(fullMethodName)
	if !ok {
		klog.Errorf("get method failed: %s", fullMethodName)
		return status.Errorf(codes.NotFound, "method not found")
	}
	request := dynamic.NewMessage(method.GetInputType())
	klog.V(4).Infof("request: %+v", request)
	if err := stream.RecvMsg(request); err != nil {
		klog.Errorf("get request failed: %s", err.Error())
		return status.Errorf(codes.Unknown, "failed to receive request")
	}
	data, err := request.MarshalJSONPB(&jsonpb.Marshaler{})
	if err != nil {
		klog.Errorf("request  MarshalJSONPB failed: %s", err.Error())
		return status.Errorf(codes.Unknown, "failed to marshal request")
	}
	klog.V(4).Infof("data: %s", string(data))
	req := definitions.Request{
		Protocol: definitions.ProtocolGRPC,
		GrpcRequest: definitions.GrpcRequest{
			Method: http.MethodPost,
			Host:   getAuthorityFromMetadata(md),
			Path:   fullMethodName,
			Header: getHeadersFromMetadata(md),
			Body:   definitions.NewBytesMessage(data),
			MD:     method,
		},
		RequestBody: data,
	}
	key := fmt.Sprintf("protocol: %s, method: %s path: %s", definitions.ProtocolHTTP, http.MethodPost, fullMethodName)
	mock, ok := m.Mocks[key]
	if !ok {
		return status.Errorf(codes.Unknown, "failed to get definitions by key: %s", key)
	}
	response, err := mock.GetMockResponse(req)
	if err != nil {
		return status.Errorf(codes.Unavailable, "err: %s", err.Error())
	}
	stream.SetTrailer(metadata.New(response.Trailer))
	if len(response.Header) > 0 {
		if err := stream.SetHeader(metadata.New(response.Header)); err != nil {
			return status.Errorf(codes.Unavailable, "failed to set header: %s", err)
		}
	}
	if len(response.Trailer) > 0 {
		stream.SetTrailer(metadata.New(response.Trailer))
	}
	if response.Code != 0 {
		return status.Errorf(codes.Code(response.Code), "expected code is: %d", response.Code)
	}
	if err := stream.SendMsg(response.Body); err != nil {
		return status.Errorf(codes.Internal, "failed to send message: %s", err)
	}
	return nil
}
func (m *Server) GetMethod(name string) (*desc.MethodDescriptor, bool) {
	val, ok := m.GRPCMethods.Load(name)
	if !ok {
		klog.Errorf("get mock definition by name: %s failed", name)
		return nil, false
	}
	return val.(*desc.MethodDescriptor), true
}
func (m *Server) loadProtos() {
	p := path.Join(m.ProjectPath, ProtosPath)
	klog.Infof("load grpc protos from path: %s", p)
	filepath.Walk(p, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			klog.Warningf("load data from path: %s failed, err: %s", path, err.Error())
			return err
		}
		if info.IsDir() {
			return nil
		}
		ext := filepath.Ext(path)
		if ext != ".proto" {
			return nil
		}
		relPath, err := filepath.Rel(p, path)
		if err != nil {
			klog.Warningf("file path: %s rel: %s, err: %s ", path, p, err.Error())
			return nil
		}
		parser := protoparse.Parser{
			ImportPaths:           []string{p},
			InferImportPaths:      false,
			IncludeSourceCodeInfo: true,
		}
		fds, err := parser.ParseFiles(relPath)
		if err != nil {
			klog.Errorf("failed to parse file: %s, err: %s", relPath, err)
			return nil
		}
		if len(fds) > 0 {
			m.EnableGRPC = true
		}
		for _, fd := range fds {
			for _, service := range fd.GetServices() {
				for _, method := range service.GetMethods() {
					klog.V(4).Infof("method: %s, fullyQualifiedName: %s, input_type: %s, output_type: %s",
						method.GetName(), method.GetFullyQualifiedName(), method.GetInputType().GetName(), method.GetOutputType().GetName())
					m.lock.Lock()
					m.GRPCMethods.Store(replaceLastDot(method.GetFullyQualifiedName()), method)
					m.lock.Unlock()
				}
			}
		}
		return nil
	})
}
func replaceLastDot(name string) string {
	raw := []byte(name)
	if i := bytes.LastIndexByte(raw, '.'); i > 0 {
		raw[i] = '/'
	}
	return string(append([]byte{'/'}, raw...))
}

func (m *Server) loadGrpc(def definitions.MockDefinition) {
	if _, exist := m.GRPCMethods.Load(def.Spec.Path); !exist {
		klog.Warningf("not found path: %s for grpc method, this definition will be ignored", def.Spec.Path)
		return
	}
}

// getAuthorityFromMetadata is used to get authority from metadata
func getAuthorityFromMetadata(md metadata.MD) string {
	if md != nil {
		values := md[":authority"]
		if len(values) != 0 {
			return values[0]
		}
	}
	return ""
}
func getHeadersFromMetadata(md metadata.MD) map[string]string {
	headers := map[string]string{}
	for key, values := range md {
		if len(values) > 0 {
			headers[key] = values[0]
		}
	}
	return headers
}
