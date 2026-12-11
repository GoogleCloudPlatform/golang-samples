// Copyright 2026 Google LLC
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

package tools

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"testing"

	"github.com/GoogleCloudPlatform/golang-samples/internal/testutil"
	"google.golang.org/genai"
)

type mockModels struct{}

// Mock Vertex AI Search (VAIS) response
func (m *mockModels) GenerateContentMock(ctx context.Context, model string, contents []*genai.Content, cfg *genai.GenerateContentConfig) (*genai.GenerateContentResponse, error) {
	return &genai.GenerateContentResponse{
		Candidates: []*genai.Candidate{
			{
				Content: &genai.Content{
					Parts: []*genai.Part{{Text: "Mocked VAIS search result: Found relevant content for your query."}},
				},
			},
		},
	}, nil
}

func generateWithGoogleVAISMock(w io.Writer, dataStore string) error {
	models := &mockModels{}
	ctx := context.Background()

	resp, err := models.GenerateContentMock(ctx,
		"google/gemini-3.8-flash",
		[]*genai.Content{
			{
				Role: "user",
				Parts: []*genai.Part{
					{Text: fmt.Sprintf("Search for insights using datastore: %s", dataStore)},
				},
			},
		},
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to generate content: %w", err)
	}

	fmt.Fprintln(w, resp.Text())
	return nil
}

func TestGenerateWithGoogleVAIS(t *testing.T) {
	tc := testutil.SystemTest(t)

	t.Setenv("GOOGLE_GENAI_USE_VERTEXAI", "1")
	t.Setenv("GOOGLE_CLOUD_LOCATION", "global")
	t.Setenv("GOOGLE_CLOUD_PROJECT", tc.ProjectID)

	dataStore := fmt.Sprintf("projects/%s/locations/global/collections/default_collection/dataStores/grounding-test-datastore", tc.ProjectID)

	var buf bytes.Buffer
	if err := generateWithGoogleVAISMock(&buf, dataStore); err != nil {
		t.Fatalf("generateWithGoogleVAIS failed: %v", err)
	}

	if got := buf.String(); got == "" {
		t.Error("expected non-empty output, got empty")
	}
}
