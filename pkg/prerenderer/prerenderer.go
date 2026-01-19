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

package prerenderer

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"path/filepath"

	"helm.sh/helm/v4/internal/plugin"
	"helm.sh/helm/v4/internal/plugin/schema"
	"helm.sh/helm/v4/pkg/chart/common"
	chart "helm.sh/helm/v4/pkg/chart/v2"
	"helm.sh/helm/v4/pkg/cli"
)

// PreRenderer is an interface for different plugin runtimes
// it may also be used without the factory for custom pre-renderers
type PreRenderer interface {
	// Run expects a chart and values before rendering. It
	// expects the modified chart and values to be returned or an
	// error if there was an issue or failure while running the pre render step
	Run(ch *chart.Chart, values common.Values) (modifiedChart *chart.Chart, modifiedValues common.Values, err error)
}

// NewPreRendererPlugin creates a PreRenderer that uses the plugin's Runtime
func NewPreRendererPlugin(settings *cli.EnvSettings, pluginName string, args ...string) (PreRenderer, error) {
	descriptor := plugin.Descriptor{
		Name: pluginName,
		Type: "prerenderer/v1",
	}
	p, err := plugin.FindPlugin(filepath.SplitList(settings.PluginsDirectory), descriptor)
	if err != nil {
		return nil, err
	}

	return &preRendererPlugin{
		plugin:   p,
		args:     args,
		settings: settings,
	}, nil
}

// preRendererPlugin implements PreRenderer by delegating to the plugin's Runtime
type preRendererPlugin struct {
	plugin   plugin.Plugin
	args     []string
	settings *cli.EnvSettings
}

// templateInfo represents a template file for JSON serialization
type templateInfo struct {
	Name string `json:"name"`
	Data string `json:"data"` // base64 encoded
}

// Run implements PreRenderer by using the plugin's Runtime
func (r *preRendererPlugin) Run(ch *chart.Chart, values common.Values) (*chart.Chart, common.Values, error) {
	// Serialize chart templates
	templates := make([]templateInfo, 0, len(ch.Templates))
	for _, t := range ch.Templates {
		if t == nil {
			continue
		}
		templates = append(templates, templateInfo{
			Name: t.Name,
			Data: base64.StdEncoding.EncodeToString(t.Data),
		})
	}

	templatesJSON, err := json.Marshal(templates)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to marshal chart templates: %w", err)
	}

	// Serialize values
	valuesJSON, err := json.Marshal(values)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to marshal values: %w", err)
	}

	// Serialize chart metadata
	metadataJSON, err := json.Marshal(ch.Metadata)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to marshal chart metadata: %w", err)
	}

	input := &plugin.Input{
		Message: schema.InputMessagePreRendererV1{
			ChartTemplates: templatesJSON,
			Values:         valuesJSON,
			ChartMetadata:  metadataJSON,
			ExtraArgs:      r.args,
		},
	}

	output, err := r.plugin.Invoke(context.Background(), input)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to invoke pre-renderer plugin %q: %w", r.plugin.Metadata().Name, err)
	}

	outputMessage := output.Message.(schema.OutputMessagePreRendererV1)

	// Deserialize modified templates
	var modifiedTemplates []templateInfo
	if len(outputMessage.ChartTemplates) > 0 {
		if err := json.Unmarshal(outputMessage.ChartTemplates, &modifiedTemplates); err != nil {
			return nil, nil, fmt.Errorf("failed to unmarshal modified chart templates: %w", err)
		}
	} else {
		// If no templates returned, use original
		modifiedTemplates = templates
	}

	// Update chart templates
	ch.Templates = make([]*common.File, 0, len(modifiedTemplates))
	for _, t := range modifiedTemplates {
		data, err := base64.StdEncoding.DecodeString(t.Data)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to decode template data for %q: %w", t.Name, err)
		}
		ch.Templates = append(ch.Templates, &common.File{
			Name: t.Name,
			Data: data,
		})
	}

	// Deserialize modified values
	var modifiedValues common.Values
	if len(outputMessage.Values) > 0 {
		if err := json.Unmarshal(outputMessage.Values, &modifiedValues); err != nil {
			return nil, nil, fmt.Errorf("failed to unmarshal modified values: %w", err)
		}
	} else {
		// If no values returned, use original
		modifiedValues = values
	}

	return ch, modifiedValues, nil
}
