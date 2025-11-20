package numbers

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupRouter(mockUC *MockUseCases) *gin.Engine {
	handler := slog.NewJSONHandler(os.Stdout, nil)
	logger := slog.New(handler)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := New(mockUC, logger)
	r.POST("/api/v1/numbers", h.AddNumberHandler)

	return r
}

func TestAddNumberHandler(t *testing.T) {
	tests := map[string]struct {
		body      map[string]any
		initMock  func(ctrl *gomock.Controller, m *MockUseCases)
		wantCode  int
		checkBody func(t *testing.T, b []byte)
	}{
		"validation_error": {
			body: map[string]any{
				"value": "not-an-int",
			},
			initMock: nil,
			wantCode: http.StatusBadRequest,
			checkBody: func(t *testing.T, b []byte) {
				var resp map[string]any
				require.NoError(t, json.Unmarshal(b, &resp))
				assert.Equal(t, "invalid request body, expected {\"value\":<int>}", resp["error"])
			},
		},
		"add_internal_error": {
			body: map[string]any{
				"value": 5,
			},
			initMock: func(ctrl *gomock.Controller, m *MockUseCases) {
				m.EXPECT().AddNumber(gomock.Any(), 5).Return(errors.New("db error"))
			},
			wantCode: http.StatusInternalServerError,
			checkBody: func(t *testing.T, b []byte) {
				var resp map[string]any
				require.NoError(t, json.Unmarshal(b, &resp))
				assert.Equal(t, "failed to insert number", resp["error"])
			},
		},
		"success": {
			body: map[string]any{
				"value": 3,
			},
			initMock: func(ctrl *gomock.Controller, m *MockUseCases) {
				gomock.InOrder(
					m.EXPECT().AddNumber(gomock.Any(), 3).Return(nil),
					m.EXPECT().GetNumbersSorted(gomock.Any()).Return([]int{1, 2, 3}, nil),
				)
			},
			wantCode: http.StatusOK,
			checkBody: func(t *testing.T, b []byte) {
				var resp []int
				require.NoError(t, json.Unmarshal(b, &resp))
				assert.Equal(t, []int{1, 2, 3}, resp)
			},
		},
	}

	for name, tc := range tests {
		name, tc := name, tc
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			mockUC := NewMockUseCases(ctrl)
			if tc.initMock != nil {
				tc.initMock(ctrl, mockUC)
			}
			r := setupRouter(mockUC)

			b, _ := json.Marshal(tc.body)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/numbers", bytes.NewReader(b))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assert.Equal(t, tc.wantCode, w.Code, w.Body.String())
			if tc.checkBody != nil {
				tc.checkBody(t, w.Body.Bytes())
			}
		})
	}
}
