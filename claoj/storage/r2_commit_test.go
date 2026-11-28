package storage

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// The bytes that were type/size-checked must be the bytes that get promoted:
// the read and the copy are pinned to the inspected ETag, so a second PUT to
// the presigned tmp key in between can't swap the object
// (audit finding r2/commit-validates-then-promotes-different-object).
func TestInspectPromote_PinnedToInspectedVersion(t *testing.T) {
	var mu sync.Mutex
	got := map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.Method == http.MethodHead:
			w.Header().Set("ETag", `"v1"`)
			w.Header().Set("Content-Length", "4")
		case r.Method == http.MethodGet:
			got["get-if-match"] = r.Header.Get("If-Match")
			w.Header().Set("ETag", `"v1"`)
			w.Write([]byte("%PDF"))
		case r.Method == http.MethodPut && r.Header.Get("X-Amz-Copy-Source") != "":
			got["copy-if-match"] = r.Header.Get("X-Amz-Copy-Source-If-Match")
			w.Write([]byte(`<CopyObjectResult><ETag>"v1"</ETag></CopyObjectResult>`))
		case r.Method == http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer srv.Close()

	once.Do(func() {})
	old := client
	client = s3.New(s3.Options{Region: "auto", BaseEndpoint: aws.String(srv.URL), UsePathStyle: true, Credentials: aws.AnonymousCredentials{}})
	t.Cleanup(func() { client = old })

	ctx := context.Background()
	obj, err := Inspect(ctx, Public, "tmp/a", 512)
	if err != nil || obj.Size != 4 || string(obj.Head) != "%PDF" {
		t.Fatalf("inspect: %+v %v", obj, err)
	}
	if err := Promote(ctx, Public, obj, "final/a", "application/pdf"); err != nil {
		t.Fatal(err)
	}
	if got["get-if-match"] != `"v1"` || got["copy-if-match"] != `"v1"` {
		t.Fatalf("not pinned to the inspected ETag: %v", got)
	}
}
