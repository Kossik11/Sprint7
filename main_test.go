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

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	city := "moscow"
	totalCafes := len(cafeList[city]) // 5

	tests := []struct {
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: totalCafes},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			url := "/cafe?city=" + city + "&count=" + strconv.Itoa(tt.count)
			req := httptest.NewRequest("GET", url, nil)
			w := httptest.NewRecorder()

			handler.ServeHTTP(w, req)

			resp := w.Result()
			require.Equal(t, http.StatusOK, resp.StatusCode)

			body := strings.TrimSpace(w.Body.String())
			cafes := strings.Split(body, ",")

			if body == "" {
				assert.Equal(t, 0, tt.want)
			} else {

				var nonEmpty []string
				for _, c := range cafes {
					if strings.TrimSpace(c) != "" {
						nonEmpty = append(nonEmpty, c)
					}
				}
				assert.Equal(t, tt.want, len(nonEmpty))
			}
		})
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	tests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, tt := range tests {
		t.Run(tt.search, func(t *testing.T) {
			url := "/cafe?city=moscow&search=" + tt.search
			req := httptest.NewRequest("GET", url, nil)
			w := httptest.NewRecorder()

			handler.ServeHTTP(w, req)

			resp := w.Result()
			require.Equal(t, http.StatusOK, resp.StatusCode)

			body := strings.TrimSpace(w.Body.String())
			cafes := strings.Split(body, ",")

			var validCafes []string
			for _, cafe := range cafes {
				cafe = strings.TrimSpace(cafe)
				if cafe != "" {
					validCafes = append(validCafes, cafe)
				}
			}

			assert.Equal(t, tt.wantCount, len(validCafes), "неверное количество кафе для search=%q", tt.search)

			searchLower := strings.ToLower(tt.search)
			for _, cafe := range validCafes {
				assert.True(t,
					strings.Contains(strings.ToLower(cafe), searchLower),
					"кафе '%s' не содержит подстроку '%s'", cafe, tt.search)
			}
		})
	}
}
