package release

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestANoticeNamesANewerReleaseAndHowToInstallIt(t *testing.T) {
	assert.Equal(t, "diskcleaner v0.28.2 is out, this is v0.20.0: go install github.com/botforge-pro/diskcleaner@v0.28.2", Notice("v0.20.0", "v0.28.2"))
}

func TestNoNoticeUnlessTheReleaseIsKnownToBeNewer(t *testing.T) {
	cases := map[string][2]string{
		"same version":                   {"v0.28.2", "v0.28.2"},
		"versions compared as numbers":   {"v0.28.2", "v0.9.0"},
		"a build past the latest tag":    {"v0.28.3-0.20261224223000-abcdef123456", "v0.28.2"},
		"a dirty build of the latest":    {"v0.28.2+dirty", "v0.28.2"},
		"a build outside go install":     {"(devel)", "v0.28.2"},
		"no release known":               {"v0.20.0", ""},
		"a release that is not a semver": {"v0.20.0", "garbage"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Empty(t, Notice(c[0], c[1]))
		})
	}
}

func TestABuildBeforeTheLatestTagIsOlder(t *testing.T) {
	assert.NotEmpty(t, Notice("v0.28.2-0.20261224223000-abcdef123456", "v0.28.2"))
}

var now = time.Date(2026, 12, 24, 23, 0, 0, 0, time.UTC)

type asker struct {
	answer string
	err    error
	asked  int
}

func (a *asker) ask() (string, error) {
	a.asked++
	return a.answer, a.err
}

func TestTheAnswerIsKeptAndReusedWhileFresh(t *testing.T) {
	dir := t.TempDir()
	a := &asker{answer: "v0.28.2"}

	assert.Equal(t, "v0.28.2", Latest(dir, now, a.ask))
	assert.Equal(t, "v0.28.2", Latest(dir, now.Add(5*time.Hour), a.ask))

	assert.Equal(t, 1, a.asked)
}

func TestAStaleAnswerIsAskedAgain(t *testing.T) {
	dir := t.TempDir()
	Latest(dir, now, (&asker{answer: "v0.28.2"}).ask)
	a := &asker{answer: "v0.29.0"}

	assert.Equal(t, "v0.29.0", Latest(dir, now.Add(7*time.Hour), a.ask))
	assert.Equal(t, "v0.29.0", Latest(dir, now.Add(8*time.Hour), a.ask))
	assert.Equal(t, 1, a.asked)
}

func TestWithoutAnAnswerTheLastKnownReleaseStands(t *testing.T) {
	dir := t.TempDir()
	Latest(dir, now, (&asker{answer: "v0.28.2"}).ask)

	assert.Equal(t, "v0.28.2", Latest(dir, now.Add(48*time.Hour), (&asker{err: errors.New("no answer within 3s")}).ask))
	garbage := &asker{answer: "garbage"}
	assert.Equal(t, "v0.28.2", Latest(dir, now.Add(55*time.Hour), garbage.ask))
	assert.Equal(t, 1, garbage.asked)
}

func TestWithoutAnAnswerOrAnyKnownReleaseNothingIsKnown(t *testing.T) {
	assert.Empty(t, Latest(t.TempDir(), now, (&asker{err: errors.New("offline")}).ask))
}

func TestAnUnreadableKeptAnswerIsAskedAgain(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "latest"), []byte("half"), 0o644))
	a := &asker{answer: "v0.28.2"}

	assert.Equal(t, "v0.28.2", Latest(dir, now, a.ask))
	assert.Equal(t, 1, a.asked)
}

func TestAFailedAskIsNotRepeatedWhileFresh(t *testing.T) {
	dir := t.TempDir()
	offline := &asker{err: errors.New("no answer within 3s")}

	assert.Empty(t, Latest(dir, now, offline.ask))
	assert.Empty(t, Latest(dir, now.Add(time.Hour), offline.ask))
	assert.Equal(t, 1, offline.asked)

	assert.Equal(t, "v0.28.2", Latest(dir, now.Add(7*time.Hour), (&asker{answer: "v0.28.2"}).ask))
}

func TestAFailedAskKeepsTheLastKnownRelease(t *testing.T) {
	dir := t.TempDir()
	Latest(dir, now, (&asker{answer: "v0.28.2"}).ask)
	offline := &asker{err: errors.New("offline")}

	assert.Equal(t, "v0.28.2", Latest(dir, now.Add(7*time.Hour), offline.ask))
	assert.Equal(t, "v0.28.2", Latest(dir, now.Add(8*time.Hour), offline.ask))
	assert.Equal(t, 1, offline.asked)
}

func TestAnAnswerKeptFromTheFutureIsAskedAgain(t *testing.T) {
	dir := t.TempDir()
	Latest(dir, now.Add(365*24*time.Hour), (&asker{answer: "v0.28.2"}).ask)
	a := &asker{answer: "v0.29.0"}

	assert.Equal(t, "v0.29.0", Latest(dir, now, a.ask))
	assert.Equal(t, 1, a.asked)
}

func TestTheProxyAnswerIsReadForItsVersion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/github.com/botforge-pro/diskcleaner/@latest", r.URL.Path)
		fmt.Fprint(w, `{"Version":"v0.28.2","Time":"2026-12-24T22:31:00Z"}`)
	}))
	defer server.Close()

	latest, err := askProxy(server.URL)

	require.NoError(t, err)
	assert.Equal(t, "v0.28.2", latest)
}

func TestAProxyThatRefusesOrAnswersBadlyIsAnError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/bad/") {
			fmt.Fprint(w, "not json")
			return
		}
		http.Error(w, "gone", http.StatusNotFound)
	}))
	defer server.Close()

	_, err := askProxy(server.URL)
	assert.ErrorContains(t, err, "404")

	_, err = askProxy(server.URL + "/bad")
	assert.ErrorContains(t, err, `answered "not json"`)

	_, err = askProxy("http://127.0.0.1:9")
	assert.Error(t, err)
}

func TestTheGoProxyNamesTheLatestRelease(t *testing.T) {
	latest, err := GoProxy()

	require.NoError(t, err, "needs the network")
	assert.Regexp(t, `^v[0-9]+\.[0-9]+\.[0-9]+$`, latest)
	assert.Empty(t, Notice(latest, "v0.28.2"))
}
