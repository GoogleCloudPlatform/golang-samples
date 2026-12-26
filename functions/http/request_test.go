// Copyright 2019 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package http

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestMakeRequest(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	}))
	defer s.Close()
	// Override the url global with the test server URL.
	urlString = s.URL

	req := httptest.NewRequest("GET", "/", strings.NewReader(""))
	rr := httptest.NewRecorder()
	MakeRequest(rr, req)

	if got, want := rr.Body.String(), "ok"; got != want {
		t.Errorf("MakeRequest got %q, want %q", got, want)
	}
}

func TestMakeRequestReusesConnection(t *testing.T) {
	defer func(u string) { urlString = u }(urlString)

	tests := []struct {
		status   int
		wantCode int
		wantBody string
	}{
		{http.StatusOK, http.StatusOK, "ok"},
		{http.StatusNotFound, http.StatusInternalServerError, "Bad StatusCode: 404\n"},
	}
	for _, tc := range tests {
		t.Run(http.StatusText(tc.status), func(t *testing.T) {
			var conns atomic.Int32
			s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				w.Write([]byte("response body"))
			}))
			s.Config.ConnState = func(_ net.Conn, state http.ConnState) {
				if state == http.StateNew {
					conns.Add(1)
				}
			}
			s.Start()
			defer s.Close()
			// Override the url global with the test server URL.
			urlString = s.URL

			for i := 0; i < 10; i++ {
				rr := httptest.NewRecorder()
				MakeRequest(rr, httptest.NewRequest("GET", "/", nil))
				if rr.Code != tc.wantCode || rr.Body.String() != tc.wantBody {
					t.Fatalf("MakeRequest (status %d) call %d got %d %q, want %d %q", tc.status, i+1, rr.Code, rr.Body.String(), tc.wantCode, tc.wantBody)
				}
			}

			if got, want := conns.Load(), int32(1); got != want {
				t.Errorf("MakeRequest (status %d) opened %d connections for 10 requests, want %d", tc.status, got, want)
			}
		})
	}
}
