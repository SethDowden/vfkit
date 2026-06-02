package rest

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Code-Hex/vz/v3"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeVMStateSaver struct {
	state     vz.VirtualMachineState
	saveErr   error
	savedPath string
	saveCalls int
}

func (f *fakeVMStateSaver) State() vz.VirtualMachineState {
	return f.state
}

func (f *fakeVMStateSaver) SaveMachineState(path string) error {
	f.saveCalls++
	f.savedPath = path
	return f.saveErr
}

// serveSaveVMState drives saveVMState through gin's full request lifecycle so
// that responses without a body (e.g. 204) are flushed to the recorder.
func serveSaveVMState(body string, vm vmStateSaver) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/vm/save", func(c *gin.Context) { saveVMState(c, vm) })

	resp := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/vm/save", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(resp, req)
	return resp
}

func TestSaveVMState(t *testing.T) {
	tests := []struct {
		name      string
		body      string
		state     vz.VirtualMachineState
		saveErr   error
		wantCode  int
		wantCalls int
	}{
		{"missing path", `{}`, vz.VirtualMachineStatePaused, nil, http.StatusBadRequest, 0},
		{"invalid json", `not json`, vz.VirtualMachineStatePaused, nil, http.StatusBadRequest, 0},
		{"not paused", `{"path":"/tmp/vm.state"}`, vz.VirtualMachineStateRunning, nil, http.StatusConflict, 0},
		{"save failure", `{"path":"/tmp/vm.state"}`, vz.VirtualMachineStatePaused, assert.AnError, http.StatusInternalServerError, 1},
		{"success", `{"path":"/tmp/vm.state"}`, vz.VirtualMachineStatePaused, nil, http.StatusNoContent, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeVMStateSaver{state: tt.state, saveErr: tt.saveErr}
			resp := serveSaveVMState(tt.body, fake)

			require.Equal(t, tt.wantCode, resp.Code)
			assert.Equal(t, tt.wantCalls, fake.saveCalls)
			if tt.wantCode == http.StatusNoContent {
				assert.Equal(t, "/tmp/vm.state", fake.savedPath)
			}
		})
	}
}
