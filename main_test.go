package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {
	requests := []struct {
		count int // передаваемое значение count
		want  int // ожидаемое количество кафе в ответе
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: len(cafeList["moscow"])}, // возвращает максимум доступного
	}

	for _, tt := range requests {
		t.Run("", func(t *testing.T) {
			req := httptest.NewRequest("GET", "/cafe?city=moscow&count="+strconv.Itoa(tt.count), nil)
			w := httptest.NewRecorder()

			mainHandle(w, req)

			require.Equal(t, http.StatusOK, w.Code)

			body := strings.TrimSpace(w.Body.String())
			var cafes []string
			if body == "" {
				cafes = []string{}
			} else {
				cafes = strings.Split(body, ",")
			}

			assert.Equal(t, tt.want, len(cafes))
		})
	}
}

func TestCafeSearch(t *testing.T) {
	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	for _, tt := range requests {
		t.Run("", func(t *testing.T) {
			req := httptest.NewRequest("GET", "/cafe?city=moscow&search="+tt.search, nil)
			w := httptest.NewRecorder()

			mainHandle(w, req)

			require.Equal(t, http.StatusOK, w.Code)

			body := strings.TrimSpace(w.Body.String())
			var cafes []string
			if body == "" {
				cafes = []string{}
			} else {
				cafes = strings.Split(body, ",")
			}

			assert.Equal(t, tt.wantCount, len(cafes))

			searchLower := strings.ToLower(tt.search)
			for _, cafe := range cafes {
				assert.True(t, strings.Contains(strings.ToLower(cafe), searchLower),
					"Кафе '%s' не содержит подстроку '%s'", cafe, tt.search)
			}
		})
	}
}
