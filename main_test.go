package main

import (
	"fmt"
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
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, len(cafeList["moscow"])},
	}

	for _, v := range requests {
		strReq := "/cafe?city=moscow&count=" + strconv.Itoa(v.count)
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", strReq, nil)
		returnCount := 0

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)
		if response.Body.String() == "" {
			returnCount = 0
		} else {
			returnCount = len(strings.Split(strings.TrimSpace(response.Body.String()), ","))
		}
		assert.Equal(t, v.want, returnCount)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, v := range requests {
		cafeNewList := []string{}
		strReq := "/cafe?city=moscow&search=" + v.search
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", strReq, nil)

		handler.ServeHTTP(response, req)

		cafeSlice := strings.Split(response.Body.String(), ",")
		fmt.Println(len(cafeSlice))

		for _, cafe := range cafeSlice {
			cafe = strings.ToLower(cafe)
			searchCafe := strings.ToLower(v.search)
			if ok := strings.Contains(cafe, searchCafe); !ok {
				continue
			}

			cafeNewList = append(cafeNewList, cafe)
			fmt.Println(cafe)
		}

		assert.Equal(t, v.wantCount, len(cafeNewList))
	}
}
