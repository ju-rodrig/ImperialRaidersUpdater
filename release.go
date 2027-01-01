package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var releasesURL = "https://api.github.com/repos/ju-rodrig/ImperialRaidersEPGP/releases?per_page=30"

const maxDownload = 50 << 20

type release struct {
	version, url, digest string
}

var client = &http.Client{Timeout: 2 * time.Minute}

func get(url string, limit int64, tell func(float64)) ([]byte, error) {
	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "ImperialRaidersUpdater")
	answer, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errNetwork, err)
	}
	defer answer.Body.Close()
	if answer.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %s", errNetwork, answer.Status)
	}
	data, err := io.ReadAll(io.LimitReader(&counter{from: answer.Body, size: answer.ContentLength, tell: tell}, limit+1))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errNetwork, err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%w: too big", errDamaged)
	}
	return data, nil
}

// counter tells how much of the download has arrived, from 0 to 1.
type counter struct {
	from       io.Reader
	size, done int64
	tell       func(float64)
}

func (c *counter) Read(p []byte) (int, error) {
	n, err := c.from.Read(p)
	c.done += int64(n)
	if c.tell != nil && c.size > 0 {
		c.tell(float64(c.done) / float64(c.size))
	}
	return n, err
}

// latestRelease finds the highest version, betas included.
func latestRelease() (release, error) {
	data, err := get(releasesURL, 5<<20, nil)
	if err != nil {
		return release{}, err
	}
	var list []struct {
		Tag    string `json:"tag_name"`
		Draft  bool   `json:"draft"`
		Assets []struct {
			Name   string `json:"name"`
			URL    string `json:"browser_download_url"`
			Digest string `json:"digest"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(data, &list); err != nil {
		return release{}, fmt.Errorf("%w: %v", errRelease, err)
	}
	var best release
	for _, one := range list {
		version := strings.TrimPrefix(one.Tag, "v")
		if one.Draft || numbers(version) == nil || (best.version != "" && !newer(version, best.version)) {
			continue
		}
		for _, file := range one.Assets {
			if file.Name == addon+"-"+version+".zip" && strings.HasPrefix(file.Digest, "sha256:") {
				best = release{version, file.URL, strings.TrimPrefix(file.Digest, "sha256:")}
			}
		}
	}
	if best.version == "" {
		return best, errRelease
	}
	return best, nil
}

// download returns the zip, only if it is exactly the file GitHub has.
func download(one release, tell func(float64)) ([]byte, error) {
	data, err := get(one.url, maxDownload, tell)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(data)
	if !strings.EqualFold(hex.EncodeToString(sum[:]), one.digest) {
		return nil, errDamaged
	}
	return data, nil
}

// numbers splits "0.29.1" into its parts. Nil if it is not that kind of version.
func numbers(version string) []int {
	var parts []int
	for _, text := range strings.Split(version, ".") {
		n, err := strconv.Atoi(text)
		if err != nil || n < 0 {
			return nil
		}
		parts = append(parts, n)
	}
	return parts
}

func newer(a, b string) bool {
	x, y := numbers(a), numbers(b)
	for i := 0; i < len(x) || i < len(y); i++ {
		var m, n int
		if i < len(x) {
			m = x[i]
		}
		if i < len(y) {
			n = y[i]
		}
		if m != n {
			return m > n
		}
	}
	return false
}
