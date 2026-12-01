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
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestDeleteContentCache(t *testing.T) {
	cacheName := setupContentCache(t)

	var buf bytes.Buffer
	if err := deleteContentCache(&buf, cacheName); err != nil {
		t.Fatalf("deleteContentCache: %v", err)
	}

	want := fmt.Sprintf("Deleted cache %q", cacheName)
	if got := buf.String(); !strings.Contains(got, want) {
		t.Errorf("deleteContentCache: got %q, want %q", got, want)
	}
}
