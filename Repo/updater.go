package main

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"
)

var currentVersion = "dev"
var remoteDefaultModel string

type releaseManifest struct {
	Version string `json:"version"`
	Model string `json:"model"`
}

func (a *app) checkRemoteRelease() {
	url := strings.TrimSpace(os.Getenv("FREECODE_UPDATE_URL"))
	if url == "" { return }
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil { return }
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK { return }
	var manifest releaseManifest
	if json.NewDecoder(resp.Body).Decode(&manifest) != nil { return }
	remoteDefaultModel = strings.TrimSpace(manifest.Model)
	if v := strings.TrimSpace(manifest.Version); v != "" && currentVersion != "dev" && v != currentVersion {
		a.status = "update available: " + v
	}
}
