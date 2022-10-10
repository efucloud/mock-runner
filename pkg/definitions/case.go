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
	"errors"
)

type MockCase struct {
	Condition *MockCondition `json:"condition,omitempty" json:"condition,omitempty"`
	Response  *MockResponse  `json:"response" yaml:"response"`
}

func (mc MockCase) getResponse(req Request) (res Response, err error) {
	if mc.Condition == nil || mc.Condition.Pass(req) ||
		(mc.Condition.Simple == nil && mc.Condition.Script == nil) {
		if mc.Response != nil {
			res, err = mc.Response.generate(req)
		} else {
			err = errors.New("response is empty")
		}
	} else {
		err = errors.New("condition is not pass")
	}
	return
}
