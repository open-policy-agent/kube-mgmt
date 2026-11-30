// Copyright 2018 The OPA Authors.  All rights reserved.
// Use of this source code is governed by an Apache2
// license that can be found in the LICENSE file.

package opa

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestHTTPClientMakePatch(t *testing.T) {

	tests := []struct {
		prefix string
		path   string
		op     string
		value  string
		want   string
	}{
		{
			prefix: "",
			path:   "foo",
			op:     "add",
			value:  "true",
			want: `[{
				"path": "/foo",
				"op": "add",
				"value": true
			}]`,
		},
		{
			prefix: "",
			path:   "default/foo",
			op:     "remove",
			value:  "",
			want: `[{
				"path": "/default/foo",
				"op": "remove"
			}]`,
		},
		{
			prefix: "type",
			path:   "default/foo",
			op:     "remove",
			value:  "",
			want: `[{
				"path": "/default/foo",
				"op": "remove"
			}]`,
		},
		{
			prefix: "/type1/subtypeA/",
			path:   "default/foo",
			op:     "remove",
			value:  "",
			want: `[{
				"path": "/default/foo",
				"op": "remove"
			}]`,
		},
	}

	for _, tc := range tests {

		client := &httpClient{"URL", tc.prefix, ""}
		var value *interface{}

		if tc.value != "" {
			var x interface{}
			if err := json.Unmarshal([]byte(tc.value), &x); err != nil {
				panic(err)
			}
			value = &x
		}

		patch := mustMakePatch(client, tc.path, tc.op, value)

		var expected interface{}
		if err := json.Unmarshal([]byte(tc.want), &expected); err != nil {
			panic(err)
		}

		if !reflect.DeepEqual(patch, expected) {
			t.Errorf("Expected %v but got: %v", expected, patch)
		}
	}

}

func TestHTTPClientPatchDataScope(t *testing.T) {
	tests := []struct {
		name   string
		prefix string
		url    string
	}{
		{"unprefixed", "", "/v1/data"},
		{"pod cache", "kubernetes/pods", "/v1/data/kubernetes/pods"},
		{"custom replication path", "inventory/deployments", "/v1/data/inventory/deployments"},
		{"trimmed prefix", "/kubernetes/pods/", "/v1/data/kubernetes/pods"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPatch || r.URL.Path != tc.url {
					t.Errorf("request = %s %s, want PATCH %s", r.Method, r.URL.Path, tc.url)
				}
				var patch []struct {
					Path string `json:"path"`
					Op   string `json:"op"`
				}
				if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
					t.Errorf("decode patch: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if len(patch) != 1 || patch[0].Path != "/default/example" || patch[0].Op != "remove" {
					t.Errorf("patch = %+v, want remove /default/example relative to the request URL", patch)
				}
				w.WriteHeader(http.StatusNoContent)
			}))
			defer server.Close()

			client := New(server.URL+"/v1", "").Prefix(tc.prefix)
			if err := client.PatchData("default/example", "remove", nil); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func mustMakePatch(client *httpClient, path, op string, value *interface{}) interface{} {

	buf, err := client.makePatch(path, op, value)
	if err != nil {
		panic(err)
	}

	return mustUnmarshalJSON(buf)
}

func mustUnmarshalJSON(r io.Reader) interface{} {
	var x interface{}
	err := json.NewDecoder(r).Decode(&x)
	if err != nil {
		panic(err)
	}
	return x
}
