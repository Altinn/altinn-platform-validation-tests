package main

import (
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
)

// fakeBlobs answers Blob Storage downloads of the blobs in the container
// reports, and 404 for anything else.
func fakeBlobs(t *testing.T, blobs map[string]string) *azblob.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := blobs[strings.TrimPrefix(r.URL.Path, "/reports/")]
		if !ok || !strings.HasPrefix(r.URL.Path, "/reports/") {
			w.Header().Set("x-ms-error-code", "BlobNotFound")
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	// Any base64 key will do, since the fake does not check the signature.
	cred, err := azblob.NewSharedKeyCredential("account", "a2V5")
	if err != nil {
		t.Fatal(err)
	}
	client, err := azblob.NewClientWithSharedKeyCredential(srv.URL+"/", cred, nil)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestAttachments(t *testing.T) {
	h := newHandler(fakeBlobs(t, map[string]string{
		"0000ecd9.png":    "png",
		"data/trace.zip":  "zip",
		"video.webm":      "webm",
		"no-extension-at": "bytes",
	}), "reports")

	tests := []struct {
		method, target string
		status         int
		contentType    string
		body           string
	}{
		{http.MethodGet, "/api/attachments/0000ecd9.png", http.StatusOK, "image/png", "png"},
		// The system's types come before Go's own, and Windows gives
		// application/x-zip-compressed for .zip; the image has only Go's.
		{http.MethodGet, "/api/attachments/data/trace.zip", http.StatusOK, mime.TypeByExtension(".zip"), "zip"},
		{http.MethodGet, "/api/attachments/video.webm", http.StatusOK, "video/webm", "webm"},
		{http.MethodGet, "/api/attachments/no-extension-at", http.StatusOK, "application/octet-stream", "bytes"},
		{http.MethodGet, "/api/attachments/missing.png", http.StatusNotFound, "", ""},
		{http.MethodGet, "/api/other", http.StatusNotFound, "", ""},
		{http.MethodPost, "/api/attachments/0000ecd9.png", http.StatusMethodNotAllowed, "", ""},
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.target, nil))
		if rec.Code != tt.status {
			t.Errorf("%s %s: status = %d, want %d", tt.method, tt.target, rec.Code, tt.status)
			continue
		}
		if tt.status != http.StatusOK {
			continue
		}
		if got := rec.Header().Get("Content-Type"); got != tt.contentType {
			t.Errorf("%s: Content-Type = %q, want %q", tt.target, got, tt.contentType)
		}
		if rec.Body.String() != tt.body {
			t.Errorf("%s: body = %q, want %q", tt.target, rec.Body, tt.body)
		}
	}
}
