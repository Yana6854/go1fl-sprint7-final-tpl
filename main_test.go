package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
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

// TestCafeCount проверяет параметр count: возвращается ровно столько кафе, сколько запросили,
//но не больше, чем есть в городе.
func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

    // Тестовая таблица: count — что просим, want — сколько ожидаем.
	requests := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, func() int {
		    // Если просим больше, чем есть в городе, вернутся все.
			if len(cafeList["moscow"]) > 100 {
				return 100
			}
			return len(cafeList["moscow"])
		}()},
	}

	for _, tc := range requests {
		url := fmt.Sprintf("/cafe?city=moscow&count=%d", tc.count)

		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)
		handler.ServeHTTP(response, req)

		// Проверяю, что запрос успешно обработан (если нет, тест остановится)
		require.Equal(t, http.StatusOK, response.Code)

		body := strings.TrimSpace(response.Body.String())

        // Считаю кафе: если пусто — 0, иначе разбиваю по ", ".
		got := 0
		if body != "" {
			got = len(strings.Split(body, ", "))
		}

		// Сравниваем реальное количество с ожидаемым.
		assert.Equal(t, tc.want, got, "Ошибка при count=%d", tc.count)
	}
}

// TestCafeSearch проверяет поиск по подстроке без учета регистра.
func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

    // search — что ищем, wantCount — сколько кафе ожидаем.
	requests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, tc := range requests {
		url := fmt.Sprintf("/cafe?city=moscow&search=%s", tc.search)

		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)
		handler.ServeHTTP(response, req)

		// Проверяем успешность обработки запроса.
		require.Equal(t, http.StatusOK, response.Code)

		body := strings.TrimSpace(response.Body.String())

		if tc.wantCount == 0 {
			assert.Empty(t, body)
		} else {
			cafes := strings.Split(body, ", ")

			// Если ничего нет, тело должно быть пустое.
			assert.Equal(t, tc.wantCount, len(cafes))

			// Проверяю, что каждое кафе содержит искомую строку (без учета регистра).
			for _, cafe := range cafes {
				assert.Contains(t, strings.ToLower(cafe), strings.ToLower(tc.search),
					"Кафе '%s' не содержит искомую строку '%s'", cafe, tc.search)
			}
		}
	}
}
