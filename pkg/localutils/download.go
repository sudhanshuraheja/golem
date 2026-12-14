package localutils

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/sudhanshuraheja/golem/pkg/logger"
	"github.com/sudhanshuraheja/golem/pkg/utils"
)

// Download saves url to a new temporary file and returns its path.
func Download(log *logger.CLILogger, name, url string) (string, error) {
	log.Info(name).Msgf("%s %s", logger.Cyan("downloading"), TinyString(url, 100))
	startTime := time.Now()

	client := &http.Client{Timeout: 10 * time.Second}
	response, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("received %d error for %s", response.StatusCode, url)
	}

	file, err := os.CreateTemp("", utils.UUID().Get())
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(file, response.Body); err != nil {
		file.Close()
		return "", err
	}
	if err := file.Close(); err != nil {
		return "", err
	}

	log.Info(name).Msgf("%s %s", logger.GreenBold("downloaded!"), TinyString(url, 100))
	log.Info(name).Msgf("         %s %s %s", logger.GreenBold("to"), TinyString(file.Name(), 100), TimeInSecs(startTime))
	return file.Name(), nil
}
