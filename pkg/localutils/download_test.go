package localutils

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/sudhanshuraheja/golem/pkg/logger"
	"github.com/sudhanshuraheja/golem/pkg/utils"
)

func TestDownload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ok" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte("hello"))
	}))
	defer server.Close()
	log := logger.NewCLILogger(2, 8)

	path, err := Download(log, "test", server.URL+"/ok")
	utils.Test().Nil(t, err)
	defer os.Remove(path)
	body, err := os.ReadFile(path)
	utils.Test().Nil(t, err)
	utils.Test().Equals(t, "hello", string(body))

	_, err = Download(log, "test", server.URL+"/missing")
	utils.Test().Contains(t, err.Error(), "404")
}
