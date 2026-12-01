// Copyright 2025 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package content_cache

import (
	"io"
	"testing"

	"github.com/GoogleCloudPlatform/golang-samples/internal/testutil"
)

// setupContentCache configures the GenAI SDK for Vertex AI and creates a
// content cache that is deleted when the test finishes.
func setupContentCache(t *testing.T) string {
	t.Helper()
	tc := testutil.SystemTest(t)

	t.Setenv("GOOGLE_GENAI_USE_VERTEXAI", "1")
	t.Setenv("GOOGLE_CLOUD_LOCATION", "global")
	t.Setenv("GOOGLE_CLOUD_PROJECT", tc.ProjectID)

	cacheName, err := createContentCache(io.Discard)
	if err != nil {
		t.Fatalf("createContentCache: %v", err)
	}
	t.Cleanup(func() {
		if err := deleteContentCache(io.Discard, cacheName); err != nil {
			t.Logf("cleanup: %v", err)
		}
	})
	return cacheName
}
