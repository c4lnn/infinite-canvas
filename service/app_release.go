package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const releaseSource = "https://raw.githubusercontent.com/c4lnn/infinite-canvas/main/"

var releaseHTTPClient = &http.Client{
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

var releaseVersionPattern = regexp.MustCompile(`^v?[0-9]+\.[0-9]+\.[0-9]+(\.[0-9]+)?$`)
var releaseItemPattern = regexp.MustCompile(`^\+\s+\[[^\]]+\]\s+\S`)

type AppRelease struct {
	Version   string `json:"version"`
	Changelog string `json:"changelog"`
}

func CheckAppRelease(ctx context.Context) (AppRelease, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	version, err := readReleaseFile(ctx, "VERSION", 128)
	if err != nil {
		return AppRelease{}, err
	}
	if !releaseVersionPattern.MatchString(version) {
		return AppRelease{}, errors.New("远程版本号无效")
	}
	changelog, err := readReleaseFile(ctx, "CHANGELOG.md", 2<<20)
	if err != nil {
		return AppRelease{}, err
	}
	inRelease := false
	for line := range strings.SplitSeq(changelog, "\n") {
		if title, ok := strings.CutPrefix(line, "## "); ok {
			heading, _, _ := strings.Cut(strings.TrimSpace(title), " - ")
			inRelease = strings.TrimPrefix(strings.TrimSpace(heading), "v") == strings.TrimPrefix(version, "v")
		} else if inRelease && releaseItemPattern.MatchString(strings.TrimSpace(line)) {
			return AppRelease{Version: version, Changelog: changelog}, nil
		}
	}
	return AppRelease{}, errors.New("更新日志缺少对应版本")
}

func readReleaseFile(ctx context.Context, name string, limit int64) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, releaseSource+name, nil)
	if err != nil {
		return "", err
	}
	resp, err := releaseHTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("读取 %s 失败：HTTP %d", name, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return "", err
	}
	if int64(len(body)) > limit {
		return "", fmt.Errorf("%s 超出大小限制", name)
	}
	return strings.TrimSpace(string(body)), nil
}
