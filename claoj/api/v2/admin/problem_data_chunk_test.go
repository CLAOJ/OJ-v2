package admin

import (
	"archive/zip"
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

func postChunk(t *testing.T, h http.Handler, url string, fields map[string]string, file []byte) *httptest.ResponseRecorder {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for k, v := range fields {
		mw.WriteField(k, v)
	}
	if file != nil {
		fw, _ := mw.CreateFormFile("chunk", "blob")
		fw.Write(file)
	}
	mw.Close()
	req := httptest.NewRequest(http.MethodPost, url, &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

// Mirrors claoj-web uploadInChunks: slices to /data/chunk, then type=batch with upload_id.
func TestAdminProblemDataUpload_Chunked(t *testing.T) {
	r := setupUploadTest(t)
	r.POST("/problem/:code/data/chunk", AdminProblemDataChunk)

	var zbuf bytes.Buffer
	zw := zip.NewWriter(&zbuf)
	for name, data := range map[string]string{"1.inp": "1 2\n", "1.out": "3\n", "2.inp": "4 5\n", "2.out": "9\n"} {
		f, _ := zw.Create("tests/" + name)
		f.Write([]byte(data))
	}
	zw.Close()
	z := zbuf.Bytes()
	id := "0123456789abcdef0123456789abcdef"
	parts := [][]byte{z[:len(z)/3], z[len(z)/3 : 2*len(z)/3], z[2*len(z)/3:]}
	for i, p := range parts {
		w := postChunk(t, r, "/problem/P1/data/chunk", map[string]string{"upload_id": id, "index": strconv.Itoa(i)}, p)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	}
	require.Equal(t, http.StatusBadRequest,
		postChunk(t, r, "/problem/P1/data/chunk", map[string]string{"upload_id": "../x", "index": "0"}, []byte("x")).Code)

	w := postForm(t, r, map[string]string{"type": "batch", "upload_id": id, "chunks": "3", "filename": "tests.zip"}, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var n int64
	db.DB.Model(&models.ProblemTestCase{}).Count(&n)
	require.EqualValues(t, 2, n)
	_, err := os.Stat(chunkDir("P1", id))
	require.True(t, os.IsNotExist(err), "chunks removed after assembly")

	// A missing slice fails cleanly instead of saving a truncated zip.
	postChunk(t, r, "/problem/P1/data/chunk", map[string]string{"upload_id": id, "index": "0"}, parts[0])
	w = postForm(t, r, map[string]string{"type": "batch", "upload_id": id, "chunks": "3", "filename": "tests.zip"}, nil)
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
}
