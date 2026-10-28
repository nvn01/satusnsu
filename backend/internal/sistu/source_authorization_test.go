package sistu

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
)

type sourceFakeDrive struct {
	rootID, fileID, outsideID                                    string
	revoked, trashed, outside, shortcut, downloadDenied, offline bool
	calls                                                        int
}

func (d *sourceFakeDrive) file() driveFile {
	f := driveFile{ID: d.fileID, Name: "evidence.pdf", MimeType: "application/pdf", Version: "1", ModifiedTime: "2026-10-28T01:00:00Z", Size: strconv.Itoa(len(d.content())), Parents: []string{d.rootID}, Trashed: d.trashed}
	f.Capabilities.CanDownload = !d.downloadDenied
	if d.outside {
		f.Parents = []string{d.outsideID}
	}
	if d.shortcut {
		f.MimeType = "application/vnd.google-apps.shortcut"
		f.ShortcutDetails.TargetID = "outside-target-12345"
	}
	return f
}
func (d *sourceFakeDrive) content() string { return "%PDF-1.7\n%" + d.fileID + "\n" }
func (d *sourceFakeDrive) RoundTrip(r *http.Request) (*http.Response, error) {
	d.calls++
	if r.URL.Scheme != "https" || r.URL.Host != "www.googleapis.com" {
		return nil, errors.New("unexpected source host")
	}
	if d.offline {
		return nil, errors.New("isolated network failure")
	}
	status := 200
	var value any
	if d.revoked {
		status = 403
		value = map[string]string{"error": "revoked"}
	} else {
		switch r.URL.Path {
		case "/drive/v3/files/" + d.rootID:
			value = driveFile{ID: d.rootID, Name: "Lab source", MimeType: "application/vnd.google-apps.folder", Version: "1"}
		case "/drive/v3/files/" + d.outsideID:
			value = driveFile{ID: d.outsideID, Name: "Outside lab root", MimeType: "application/vnd.google-apps.folder", Version: "1", Parents: []string{}}
		case "/drive/v3/files/" + d.fileID:
			if r.URL.Query().Get("alt") == "media" {
				return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(d.content())), Request: r}, nil
			}
			value = d.file()
		case "/drive/v3/files":
			files := []driveFile{}
			if !d.outside {
				files = append(files, d.file())
			}
			value = map[string]any{"files": files}
		default:
			status = 404
			value = map[string]string{"error": "not found"}
		}
	}
	raw, _ := json.Marshal(value)
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(string(raw))), Request: r}, nil
}

func installSourceFakeDrive(t *testing.T, lab string) *sourceFakeDrive {
	t.Helper()
	key := strings.ReplaceAll(testID(), "-", "")
	f := &sourceFakeDrive{rootID: "root-source-" + key, fileID: "file-source-" + key, outsideID: "outside-source-" + key}
	t.Setenv("SISTU_DRIVE_SERVICE_ACCOUNT_JSON", "")
	t.Setenv("SISTU_DRIVE_REFRESH_TOKEN", "")
	t.Setenv("SISTU_DRIVE_CLIENT_ID", "")
	t.Setenv("SISTU_DRIVE_CLIENT_SECRET", "")
	t.Setenv("SISTU_DRIVE_ACCESS_TOKEN", "isolated-fixture-token")
	roots, _ := json.Marshal(map[string][]string{lab: {f.rootID}})
	t.Setenv("SISTU_DRIVE_ALLOWED_ROOTS", string(roots))
	prior := sourceHTTPClient
	sourceHTTPClient = &http.Client{Transport: f}
	t.Cleanup(func() { sourceHTTPClient = prior })
	return f
}

func TestCapturedDriveReadRevalidatesCurrentAccess(t *testing.T) {
	for _, scenario := range []string{"allowed", "moved", "trashed", "token-revoked", "download-denied", "shortcut", "root-disabled", "offline"} {
		t.Run(scenario, func(t *testing.T) {
			f := installSourceFakeDrive(t, "lab-a")
			switch scenario {
			case "moved":
				f.outside = true
			case "trashed":
				f.trashed = true
			case "token-revoked":
				f.revoked = true
			case "download-denied":
				f.downloadDenied = true
			case "shortcut":
				f.shortcut = true
			case "root-disabled":
				t.Setenv("SISTU_DRIVE_ALLOWED_ROOTS", "{}")
			case "offline":
				f.offline = true
			}
			err := authorizeCapturedDriveVersion(context.Background(), "lab-a", f.rootID, f.fileID)
			if scenario == "allowed" {
				if err != nil {
					t.Fatal(err)
				}
				if f.calls < 3 {
					t.Fatal("file/root access was not freshly checked")
				}
				return
			}
			if err == nil {
				t.Fatal("captured source still accessible after source access changed")
			}
			var p problem
			if !errors.As(err, &p) || (p.status != 403 && p.status != 503) {
				t.Fatalf("unexpected authorization failure: %v", err)
			}
		})
	}
}
