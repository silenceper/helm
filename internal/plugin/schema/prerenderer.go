/*
Copyright The Helm Authors.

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

package schema

// InputMessagePreRendererV1 implements Input.Message
type InputMessagePreRendererV1 struct {
	// ChartTemplates contains the chart templates as JSON
	// Each template is represented as {"name": "templates/xxx.yaml", "data": "base64-encoded-content"}
	ChartTemplates []byte `json:"chartTemplates"`
	// Values contains the original values as JSON
	Values []byte `json:"values"`
	// ChartMetadata contains the chart metadata as JSON
	ChartMetadata []byte `json:"chartMetadata"`
	// from CLI --pre-renderer-args
	ExtraArgs []string `json:"extraArgs"`
}

type OutputMessagePreRendererV1 struct {
	// ModifiedChartTemplates contains the modified chart templates as JSON
	// Same format as ChartTemplates in input
	ChartTemplates []byte `json:"chartTemplates"`
	// ModifiedValues contains the modified values as JSON
	Values []byte `json:"values"`
}

type ConfigPreRendererV1 struct{}

func (c *ConfigPreRendererV1) Validate() error {
	return nil
}
