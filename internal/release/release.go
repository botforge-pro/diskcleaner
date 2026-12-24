package release

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

const (
	module   = "github.com/botforge-pro/diskcleaner"
	proxy    = "https://proxy.golang.org"
	freshFor = 6 * time.Hour
	askFor   = 3 * time.Second
	keptName = "latest"
	noneKept = "-"
)

func Notice(installed, latest string) string {
	if !semver.IsValid(installed) || !semver.IsValid(latest) || semver.Compare(installed, latest) >= 0 {
		return ""
	}
	return fmt.Sprintf("diskcleaner %s is out, this is %s: go install %s@%s", latest, installed, module, latest)
}

func Latest(dir string, now time.Time, ask func() (string, error)) string {
	kept, checked, found := readKept(dir)
	if age := now.Sub(checked); found && age >= 0 && age < freshFor {
		return kept
	}
	answer, err := ask()
	if err == nil && semver.IsValid(answer) {
		kept = answer
	}
	keep(dir, kept, now)
	return kept
}

func keep(dir, version string, now time.Time) {
	if version == "" {
		version = noneKept
	}
	_ = os.WriteFile(filepath.Join(dir, keptName), []byte(version+" "+strconv.FormatInt(now.Unix(), 10)), 0o644)
}

func readKept(dir string) (string, time.Time, bool) {
	content, err := os.ReadFile(filepath.Join(dir, keptName))
	if err != nil {
		return "", time.Time{}, false
	}
	version, seconds, found := strings.Cut(strings.TrimSpace(string(content)), " ")
	unix, err := strconv.ParseInt(seconds, 10, 64)
	if !found || err != nil {
		return "", time.Time{}, false
	}
	if version == noneKept {
		return "", time.Unix(unix, 0), true
	}
	if !semver.IsValid(version) {
		return "", time.Time{}, false
	}
	return version, time.Unix(unix, 0), true
}

func GoProxy() (string, error) {
	return askProxy(proxy)
}

func askProxy(base string) (string, error) {
	url := base + "/" + module + "/@latest"
	client := http.Client{Timeout: askFor}
	response, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<16))
	if err != nil {
		return "", fmt.Errorf("%s: %w", url, err)
	}
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s: %s", url, response.Status)
	}
	var listed struct{ Version string }
	if err := json.Unmarshal(body, &listed); err != nil {
		return "", fmt.Errorf("%s answered %q: %w", url, body, err)
	}
	return listed.Version, nil
}
