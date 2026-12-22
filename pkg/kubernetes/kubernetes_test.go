/*
Copyright 2026 The Dapr Authors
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

package kubernetes

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/go-containerregistry/pkg/crane"
	"github.com/google/go-containerregistry/pkg/registry"
	"github.com/google/go-containerregistry/pkg/v1/empty"
	"github.com/google/go-containerregistry/pkg/v1/mutate"
	"github.com/google/go-containerregistry/pkg/v1/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestGetVersionLatestFromCustomRegistry checks that the latest version comes
// from an image that the Helm chart pulls. The registry in the test holds only
// the images of the chart. It does not hold the dapr image.
func TestGetVersionLatestFromCustomRegistry(t *testing.T) {
	tests := []struct {
		name string
		// registryPath is the part of --image-registry after the host.
		registryPath string
	}{
		{name: "registry host only", registryPath: ""},
		{name: "organization, as in ghcr.io/dapr", registryPath: "/dapr"},
		{name: "user, as in docker.io/username", registryPath: "/username"},
		{name: "directory, as in docker.io/username/directory", registryPath: "/username/directory"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(registry.New())
			t.Cleanup(srv.Close)
			registryURI := strings.TrimPrefix(srv.URL, "http://") + tc.registryPath

			values, err := daprChartValues(InitConfiguration{ImageRegistryURI: registryURI}, "1.5.1")
			require.NoError(t, err)
			global, ok := values["global"].(map[string]interface{})
			require.True(t, ok)
			assert.Equal(t, registryURI, global["registry"])

			image := mutate.MediaType(empty.Image, types.DockerManifestSchema2)
			for _, name := range []string{"daprd", "injector", "operator", "placement", "scheduler", "sentry"} {
				for _, tag := range []string{"1.4.4", "1.5.1", "1.6.0-rc.1"} {
					require.NoError(t, crane.Push(image, registryURI+"/"+name+":"+tag))
				}
			}

			version, err := getVersion(daprChartName, latestVersion, registryURI)
			require.NoError(t, err)
			assert.Equal(t, "1.5.1", version)
		})
	}
}

func TestGetVersionPinned(t *testing.T) {
	// A pinned version needs no registry lookup.
	version, err := getVersion(daprChartName, "1.5.1", "registry.invalid/dapr")
	require.NoError(t, err)
	assert.Equal(t, "1.5.1", version)
}
