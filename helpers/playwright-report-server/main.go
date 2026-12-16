// The report server serves the files of the Playwright reports, such as
// screenshots, videos and traces, from the blob container that
// run-playwright-tests.sh uploads them to. The Static Web App with the reports
// passes /api/attachments/<file> on to it, with /api still on the path.
//
// It runs as a container app, one for each environment of the Static Web App;
// see helpers/playwright-report-server/README.md.
package main

import (
	"cmp"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"path"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
)

func main() {
	account := os.Getenv("AZURE_STORAGE_ACCOUNT")
	cred, err := azblob.NewSharedKeyCredential(account, os.Getenv("AZURE_STORAGE_KEY"))
	if err != nil {
		log.Fatalf("storage key: %v", err)
	}
	client, err := azblob.NewClientWithSharedKeyCredential(fmt.Sprintf("https://%s.blob.core.windows.net/", account), cred, nil)
	if err != nil {
		log.Fatalf("storage client: %v", err)
	}

	addr := ":" + cmp.Or(os.Getenv("PORT"), "8080")
	log.Printf("Listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, newHandler(client, os.Getenv("AZURE_STORAGE_CONTAINER"))))
}

// newHandler serves GET /api/attachments/<file> from the blob <file> in
// container, with the content type of its extension.
func newHandler(client *azblob.Client, container string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/attachments/{file...}", func(w http.ResponseWriter, r *http.Request) {
		file := r.PathValue("file")
		resp, err := client.DownloadStream(r.Context(), container, file, nil)
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to download blob: %v", err), http.StatusNotFound)
			return
		}
		defer resp.Body.Close()

		contentType := mime.TypeByExtension(path.Ext(file))
		if contentType == "" {
			contentType = "application/octet-stream"
		}
		w.Header().Set("Content-Type", contentType)
		if _, err := io.Copy(w, resp.Body); err != nil {
			log.Printf("stream %s: %v", file, err)
		}
	})
	return mux
}
