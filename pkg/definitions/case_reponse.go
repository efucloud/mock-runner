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

type MockResponse struct {
	Simple *SimpleResponse `json:"simple,omitempty" yaml:"simple,omitempty"`
	Script *ScriptResponse `json:"script,omitempty" yaml:"script,omitempty"`
}

func (c *MockResponse) Type() string {
	if c.Simple != nil {
		return ResponseTypeSimple
	}
	return ResponseTypeScript
}
func (c MockResponse) generate(req Request) (res Response, err error) {
	if c.Type() == ResponseTypeSimple {
		return c.Simple.getResponse(req)
	} else if c.Type() == ResponseTypeScript {
		return c.Script.getResponse(req)
	}
	return
}
