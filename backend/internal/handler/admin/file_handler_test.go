package admin

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/suwahadi/seafarerscrew/backend/internal/model"
	"github.com/suwahadi/seafarerscrew/backend/internal/service"
	"github.com/suwahadi/seafarerscrew/backend/internal/support/apperr"
	"github.com/suwahadi/seafarerscrew/backend/internal/support/filecheck"
)

type stubFiles struct {
	got service.UploadInput
}

func (s *stubFiles) MaxUploadBytes(context.Context) (int64, error) { return 1 << 20, nil }

func (s *stubFiles) Upload(_ context.Context, in service.UploadInput) (model.File, error) {
	s.got = in
	if strings.HasSuffix(in.Filename, ".exe") {
		return model.File{}, filecheck.InvalidName("Files with a double extension are not accepted.")
	}
	return model.File{ID: uuid.New(), StorageKey: "crews/2026/10/abcdefghijkl.webp", OriginalName: in.Filename, MimeType: "image/webp", Status: model.FileReady}, nil
}

func (s *stubFiles) Get(_ context.Context, id uuid.UUID) (model.File, error) {
	if id == uuid.Nil {
		return model.File{}, apperr.NotFound("File")
	}
	return model.File{ID: id, MimeType: "image/webp"}, nil
}

func (s *stubFiles) Open(_ context.Context, id uuid.UUID) (service.FileContent, error) {
	if id == uuid.Nil {
		return service.FileContent{}, apperr.NotFound("File")
	}
	return service.FileContent{
		Body: io.NopCloser(strings.NewReader("RIFF-passport")), Size: 13, MimeType: "image/webp",
		Disposition: `inline; filename="passport.webp"`,
	}, nil
}

func (s *stubFiles) Delete(_ context.Context, id uuid.UUID) error {
	if id == uuid.Nil {
		return apperr.NotFound("File")
	}
	return nil
}

func multipartBody(t *testing.T, fields map[string]string, filename string, data []byte) (*bytes.Buffer, string) {
	t.Helper()
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	for k, v := range fields {
		require.NoError(t, mw.WriteField(k, v))
	}
	if filename != "" {
		w, err := mw.CreateFormFile("file", filename)
		require.NoError(t, err)
		_, _ = w.Write(data)
	}
	require.NoError(t, mw.Close())
	return &b, mw.FormDataContentType()
}

func TestUploadHandlerParsesMultipart(t *testing.T) {
	stub := &stubFiles{}
	owner := uuid.New()
	body, ct := multipartBody(t, map[string]string{"context": "photo", "owner_type": "crews", "owner_id": owner.String()}, "me.jpg", []byte("jpegdata"))
	req := httptest.NewRequest(http.MethodPost, "/files", body)
	req.Header.Set("Content-Type", ct)
	rec := httptest.NewRecorder()
	NewFileHandler(stub).Upload(rec, req)

	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	assert.Equal(t, filecheck.ContextPhoto, stub.got.Context)
	assert.Equal(t, "me.jpg", stub.got.Filename)
	assert.Equal(t, "jpegdata", string(stub.got.Data))
	assert.Equal(t, &owner, stub.got.OwnerID)
	assert.NotContains(t, rec.Body.String(), "abcdefghijkl", "storage keys are never exposed")
}

func TestUploadHandlerErrors(t *testing.T) {
	cases := []struct {
		name   string
		fields map[string]string
		file   string
		data   []byte
		ct     string
		status int
		code   string
	}{
		{"not multipart", nil, "", nil, "application/json", http.StatusUnsupportedMediaType, "unsupported_media_type"},
		{"missing file", map[string]string{"context": "photo"}, "", nil, "", http.StatusUnprocessableEntity, "validation_failed"},
		{"unknown context", map[string]string{"context": "evil"}, "a.jpg", []byte("x"), "", http.StatusUnprocessableEntity, "validation_failed"},
		{"owner id without type", map[string]string{"context": "photo", "owner_id": uuid.NewString()}, "a.jpg", []byte("x"), "", http.StatusUnprocessableEntity, "validation_failed"},
		{"too large", map[string]string{"context": "photo"}, "a.jpg", make([]byte, 2<<20), "", http.StatusRequestEntityTooLarge, filecheck.CodeTooLarge},
		{"service rejection", map[string]string{"context": "applicant"}, "cv.pdf.exe", []byte("MZ"), "", http.StatusUnprocessableEntity, filecheck.CodeInvalidName},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body, ct := multipartBody(t, tc.fields, tc.file, tc.data)
			if tc.ct != "" {
				ct = tc.ct
			}
			req := httptest.NewRequest(http.MethodPost, "/files", body)
			req.Header.Set("Content-Type", ct)
			rec := httptest.NewRecorder()
			NewFileHandler(&stubFiles{}).Upload(rec, req)
			assert.Equal(t, tc.status, rec.Code, rec.Body.String())
			assert.Contains(t, rec.Body.String(), `"code":"`+tc.code+`"`)
		})
	}
}

func TestFileURLAndDelete(t *testing.T) {
	r := chi.NewRouter()
	h := NewFileHandler(&stubFiles{})
	r.Get("/files/{id}/url", h.URL)
	r.Delete("/files/{id}", h.Delete)

	id := uuid.New()
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/files/"+id.String()+"/url", nil))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"data":{"url":"/api/admin/v1/files/`+id.String()+`/content"}}`, rec.Body.String(), "the link points at the session-only API, never at the object store")

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/files/"+uuid.Nil.String()+"/url", nil))
	assert.Equal(t, http.StatusNotFound, rec.Code)

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/files/not-a-uuid/url", nil))
	assert.Equal(t, http.StatusNotFound, rec.Code)

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/files/"+uuid.Nil.String(), nil))
	assert.Equal(t, http.StatusNotFound, rec.Code)

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/files/"+uuid.NewString(), nil))
	assert.Equal(t, http.StatusNoContent, rec.Code)
}

func TestFileContentStreamsTheFileWithPrivateHeaders(t *testing.T) {
	r := chi.NewRouter()
	r.Get("/files/{id}/content", NewFileHandler(&stubFiles{}).Content)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/files/"+uuid.NewString()+"/content", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "RIFF-passport", rec.Body.String())
	assert.Equal(t, "image/webp", rec.Header().Get("Content-Type"))
	assert.Equal(t, "13", rec.Header().Get("Content-Length"))
	assert.Equal(t, `inline; filename="passport.webp"`, rec.Header().Get("Content-Disposition"))
	assert.Equal(t, "private, no-store", rec.Header().Get("Cache-Control"))
	assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
	assert.Contains(t, rec.Header().Get("Content-Security-Policy"), "sandbox")

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/files/"+uuid.Nil.String()+"/content", nil))
	assert.Equal(t, http.StatusNotFound, rec.Code)
}
