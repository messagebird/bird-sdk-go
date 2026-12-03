package bird

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"strings"

	"github.com/messagebird/bird-sdk-go/internal/oapi"
	"github.com/messagebird/bird-sdk-go/option"
)

// WhatsappFilesService uploads files to send in WhatsApp messages by id, and
// reads them back. Reach it via Client.Whatsapp.Files.
type WhatsappFilesService struct{ resource }

// WhatsappFilesCreateParams is one file to upload for a WhatsApp number.
type WhatsappFilesCreateParams struct {
	// From is the connected E.164 number the file is uploaded with. Only a
	// message from this number can send the file. Required.
	From string
	// File is buffered up to the 100 MB limit so retries resend the same bytes.
	// Cancellation is checked between reads; the reader must return for it to take effect.
	File io.Reader
	// Filename names the file part. It becomes the file's name unless Name is set.
	Filename string
	// Name stores the file under this name instead of Filename.
	Name *string
	// MimeType is the file's media type. Nil uses the type detected from the
	// contents; set it for an Office document or AAC, AMR, M4A or 3GPP media.
	MimeType *string
}

// WhatsAppFileContent is a stored WhatsApp file's bytes. ContentType and
// Filename are what the server declared for it.
type WhatsAppFileContent struct {
	Data        []byte
	ContentType string
	Filename    string
}

// Create uploads a file once to send to many recipients by its id. The file is
// handed to WhatsApp for the number in From, and only a message from that
// number can send it: pass the id as FileId on an image, video, audio, sticker
// or document send, or on a template's media header parameter.
//
// The file is kept for 30 days after it is uploaded, and a send within 24
// hours of that time is refused. Each call stores a new file; a retry reuses
// the call's idempotency key, so it returns the first result without uploading
// the file to WhatsApp again. A large file over a slow link can outlast the
// default per-attempt timeout; pass option.WithTimeout for it.
func (s *WhatsappFilesService) Create(ctx context.Context, params WhatsappFilesCreateParams, opts ...option.RequestOption) (*WhatsAppFile, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if params.File == nil {
		return nil, errors.New("bird: WhatsappFilesCreateParams.File is required")
	}
	// The server's limit; reading one byte past it bounds memory for an endless reader.
	const maxFileBytes = 100 << 20
	data, err := io.ReadAll(io.LimitReader(uploadReader{ctx: ctx, reader: params.File}, maxFileBytes+1))
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	if err != nil {
		return nil, err
	}
	if len(data) > maxFileBytes {
		return nil, errors.New("bird: WhatsApp file exceeds 104,857,600 bytes")
	}
	contentType, body, err := whatsappFileUploadBody(params, data)
	if err != nil {
		return nil, err
	}
	resp, err := s.post(ctx, opts, func(ctx context.Context, idempotencyKey string, cfg requestConfig) (*http.Response, error) {
		op := &oapi.CreateWhatsAppFileParams{IdempotencyKey: idempotencyKey}
		return s.client.oapi.CreateWhatsAppFileWithBody(ctx, op, contentType, bytes.NewReader(body), cfg...)
	})
	if err != nil {
		return nil, err
	}
	var out WhatsAppFile
	if err := decodeBody(resp, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Download reads the bytes of a stored WhatsApp file, with the content type and
// filename it was stored under. A file past its 30-day expiry returns a 404
// *APIError.
func (s *WhatsappFilesService) Download(ctx context.Context, fileID string, opts ...option.RequestOption) (*WhatsAppFileContent, error) {
	body, meta, err := s.getFile(ctx, opts, func(ctx context.Context, cfg requestConfig) (*http.Response, error) {
		return s.client.oapi.GetWhatsAppFileContent(ctx, oapi.WhatsAppFileID(fileID), nil, cfg...)
	})
	if err != nil {
		return nil, err
	}
	return &WhatsAppFileContent{
		Data:        body,
		ContentType: mediaContentType(meta.Header.Get("Content-Type")),
		Filename:    dispositionFilename(meta.Header),
	}, nil
}

// whatsappFileUploadBody encodes the multipart/form-data body once, so every
// attempt sends the same bytes and boundary. The server reads the form as a
// stream: it sees only the fields sent before the file and refuses a part
// after it, so the file goes last.
func whatsappFileUploadBody(params WhatsappFilesCreateParams, data []byte) (string, []byte, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	if err := w.WriteField("from", params.From); err != nil {
		return "", nil, err
	}
	if params.Name != nil {
		if err := w.WriteField("name", *params.Name); err != nil {
			return "", nil, err
		}
	}
	if params.MimeType != nil {
		if err := w.WriteField("mime_type", *params.MimeType); err != nil {
			return "", nil, err
		}
	}
	// CreateFormFile escapes quotes but not line breaks, which would end the header.
	part, err := w.CreateFormFile("file", strings.NewReplacer("\r", "", "\n", "").Replace(params.Filename))
	if err != nil {
		return "", nil, err
	}
	if _, err := part.Write(data); err != nil {
		return "", nil, err
	}
	if err := w.Close(); err != nil {
		return "", nil, err
	}
	return w.FormDataContentType(), buf.Bytes(), nil
}
