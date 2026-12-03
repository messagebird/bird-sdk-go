package bird_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"
	"sync"
	"testing"

	bird "github.com/messagebird/bird-sdk-go"
	"github.com/messagebird/bird-sdk-go/option"
)

const whatsappFileJSON = `{"id":"waf_01kyb2m4xq7whs0d8n3prv6tez","from":"+13124495648","name":"invoice-4821.pdf","mime_type":"application/pdf","size":42,"created_at":"2026-12-01T00:00:00Z","expires_at":"2026-12-31T00:00:00Z"}`

type whatsappUploadSeen struct {
	method, path, idempotencyKey string
	order                        []string
	fields                       map[string]string
	filename                     string
	data, rawBody                []byte
}

func readWhatsappUpload(t *testing.T, r *http.Request) whatsappUploadSeen {
	t.Helper()
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/form-data" {
		t.Fatalf("Content-Type = %q, want multipart/form-data with a boundary", r.Header.Get("Content-Type"))
	}
	seen := whatsappUploadSeen{
		method: r.Method, path: r.URL.Path, idempotencyKey: r.Header.Get("Idempotency-Key"),
		fields: map[string]string{}, rawBody: raw,
	}
	mr := multipart.NewReader(bytes.NewReader(raw), params["boundary"])
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("next part: %v", err)
		}
		value, _ := io.ReadAll(part)
		seen.order = append(seen.order, part.FormName())
		if part.FormName() == "file" {
			seen.filename, seen.data = part.FileName(), value
		} else {
			seen.fields[part.FormName()] = string(value)
		}
	}
	return seen
}

// The server reads the form as a stream and sees only the fields sent before
// the file, so the file must be the last part.
func TestWhatsappFilesCreateSendsTheFieldsBeforeTheFile(t *testing.T) {
	t.Parallel()
	var seen whatsappUploadSeen
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		seen = readWhatsappUpload(t, r)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, whatsappFileJSON)
	})
	client := newClient(t, server)

	file, err := client.Whatsapp.Files.Create(context.Background(), bird.WhatsappFilesCreateParams{
		From:     "+13124495648",
		File:     bytes.NewReader(attachmentPDF),
		Filename: "invoice\r\n-4821.pdf",
		Name:     bird.Ptr("Invoice 4821.pdf"),
		MimeType: bird.Ptr("application/pdf"),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if seen.method != http.MethodPost || seen.path != "/v1/whatsapp/files" {
		t.Errorf("request = %s %s, want POST /v1/whatsapp/files", seen.method, seen.path)
	}
	if got := strings.Join(seen.order, ","); got != "from,name,mime_type,file" {
		t.Errorf("part order = %s, want from,name,mime_type,file", got)
	}
	if seen.fields["from"] != "+13124495648" || seen.fields["name"] != "Invoice 4821.pdf" || seen.fields["mime_type"] != "application/pdf" {
		t.Errorf("fields = %v", seen.fields)
	}
	if seen.filename != "invoice-4821.pdf" || !bytes.Equal(seen.data, attachmentPDF) {
		t.Errorf("file part = %q (%d bytes), want invoice-4821.pdf with the uploaded bytes", seen.filename, len(seen.data))
	}
	if seen.idempotencyKey == "" || file.Id != "waf_01kyb2m4xq7whs0d8n3prv6tez" || file.From != "+13124495648" {
		t.Errorf("Idempotency-Key = %q, file = %+v", seen.idempotencyKey, file)
	}

	if _, err := client.Whatsapp.Files.Create(context.Background(), bird.WhatsappFilesCreateParams{
		From: "+13124495648", File: bytes.NewReader(attachmentPDF), Filename: "invoice-4821.pdf",
	}); err != nil {
		t.Fatalf("Create without name or mime_type: %v", err)
	}
	if got := strings.Join(seen.order, ","); got != "from,file" {
		t.Errorf("part order = %s, want from,file", got)
	}
}

// The reader is drained once, so a retry must resend the same body under the
// same key; the server replays the first result instead of uploading again.
func TestWhatsappFilesCreateRetriesWithTheSameBodyAndKey(t *testing.T) {
	t.Parallel()
	var (
		mu       sync.Mutex
		attempts []whatsappUploadSeen
	)
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		seen := readWhatsappUpload(t, r)
		mu.Lock()
		attempts = append(attempts, seen)
		n := len(attempts)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if n == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = io.WriteString(w, `{"error":{"type":"service_unavailable_error","code":"E00503","message":"try again"}}`)
			return
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, whatsappFileJSON)
	})

	if _, err := newClient(t, server, option.WithMaxRetries(1)).Whatsapp.Files.Create(context.Background(), bird.WhatsappFilesCreateParams{
		From: "+13124495648", File: bytes.NewReader(attachmentPDF), Filename: "invoice-4821.pdf",
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if len(attempts) != 2 {
		t.Fatalf("attempts = %d, want 2", len(attempts))
	}
	if attempts[0].idempotencyKey == "" || attempts[0].idempotencyKey != attempts[1].idempotencyKey {
		t.Errorf("Idempotency-Key %q then %q, want one key reused", attempts[0].idempotencyKey, attempts[1].idempotencyKey)
	}
	if !bytes.Equal(attempts[0].rawBody, attempts[1].rawBody) || !bytes.Equal(attempts[1].data, attachmentPDF) {
		t.Error("the retry did not resend the identical multipart body")
	}
}

func TestWhatsappFilesCreateUsesTheCallersIdempotencyKey(t *testing.T) {
	t.Parallel()
	var key string
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		key = r.Header.Get("Idempotency-Key")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, whatsappFileJSON)
	})
	if _, err := newClient(t, server).Whatsapp.Files.Create(context.Background(), bird.WhatsappFilesCreateParams{
		From: "+13124495648", File: bytes.NewReader(attachmentPDF), Filename: "invoice-4821.pdf",
	}, option.WithIdempotencyKey("invoice-4821-upload")); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if key != "invoice-4821-upload" {
		t.Errorf("Idempotency-Key = %q, want invoice-4821-upload", key)
	}
}

func TestWhatsappFilesCreateRejectsInvalidInputBeforeSending(t *testing.T) {
	t.Parallel()
	for _, scenario := range []string{"no file", "canceled before read", "oversized"} {
		t.Run(scenario, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var reader io.Reader
			switch scenario {
			case "oversized":
				remaining := 100<<20 + 1
				reader = uploadReaderFunc(func(p []byte) (int, error) {
					if remaining == 0 {
						t.Fatal("read beyond the upload limit plus one byte")
					}
					n := min(len(p), remaining)
					clear(p[:n])
					remaining -= n
					return n, nil
				})
			case "canceled before read":
				cancel()
				reader = uploadReaderFunc(func([]byte) (int, error) {
					t.Fatal("read input after cancellation")
					return 0, io.EOF
				})
			}
			server := newServer(t, func(http.ResponseWriter, *http.Request) {
				t.Error("sent invalid upload")
			})
			_, err := newClient(t, server).Whatsapp.Files.Create(ctx, bird.WhatsappFilesCreateParams{
				From: "+13124495648", File: reader, Filename: "invoice-4821.pdf",
			})
			switch scenario {
			case "oversized":
				if err == nil || !strings.Contains(err.Error(), "104,857,600 bytes") {
					t.Fatalf("error = %v, want upload size refusal", err)
				}
			case "no file":
				if err == nil || !strings.Contains(err.Error(), "File is required") {
					t.Fatalf("error = %v, want missing file refusal", err)
				}
			default:
				if err != context.Canceled {
					t.Fatalf("error = %v, want context.Canceled", err)
				}
			}
		})
	}
}

func TestWhatsappFilesDownloadReturnsTheBytesTypeAndFilename(t *testing.T) {
	t.Parallel()
	var path string
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		w.Header().Set("Content-Type", "application/pdf")
		// The server's form: an ASCII fallback plus the RFC 5987 original.
		w.Header().Set("Content-Disposition", `attachment; filename="factura _rbol.pdf"; filename*=UTF-8''factura%20%C3%A1rbol.pdf`)
		_, _ = w.Write(attachmentPDF)
	})

	file, err := newClient(t, server).Whatsapp.Files.Download(context.Background(), "waf_01kyb2m4xq7whs0d8n3prv6tez")
	if err != nil {
		t.Fatalf("Download: %v", err)
	}
	if path != "/v1/whatsapp/files/waf_01kyb2m4xq7whs0d8n3prv6tez/content" {
		t.Errorf("path = %q", path)
	}
	if !bytes.Equal(file.Data, attachmentPDF) || file.ContentType != "application/pdf" || file.Filename != "factura árbol.pdf" {
		t.Errorf("file = %d bytes, %q, %q; want the PDF, application/pdf, factura árbol.pdf", len(file.Data), file.ContentType, file.Filename)
	}
}

func TestWhatsappFilesDownloadMapsAnExpiredFileToAPIError(t *testing.T) {
	t.Parallel()
	server := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `{"error":{"type":"not_found_error","code":"E00404","message":"file not found"}}`)
	})

	_, err := newClient(t, server).Whatsapp.Files.Download(context.Background(), "waf_01kyb2m4xq7whs0d8n3prv6tez")
	var apiErr *bird.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound {
		t.Fatalf("err = %v (%T), want a 404 *bird.APIError", err, err)
	}
}
