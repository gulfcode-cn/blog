package main

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"
)

// 测试用错误的内部说明与对外提示不同，防止误把 Error() 写入响应。
type titleValidationError struct{}

func (titleValidationError) Error() string { return "private validation context" }

func (titleValidationError) validationDetails() (field, message string) {
	return "title", "must not be blank"
}

func TestWriteValidationError(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want map[string]string
	}{
		{
			"wrapped custom error",
			fmt.Errorf("private request context: %w", titleValidationError{}),
			map[string]string{"error": "invalid_post", "field": "title", "message": "must not be blank"},
		},
		{
			"no public details",
			errors.New("private parser details"),
			map[string]string{"error": "invalid_post"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			writeValidationError(w, "invalid_post", tc.err)
			var got map[string]string
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != http.StatusBadRequest || !maps.Equal(got, tc.want) {
				t.Fatalf("want 400 %v, got %d %s, err=%v", tc.want, w.Code, w.Body, err)
			}
		})
	}
}
