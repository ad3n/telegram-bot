package bot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"sync"
)

const (
	maxPooledAPIResultCapacity = 64 << 10
	apiResponseReadBufferSize  = 1 << 10
)

var apiResponsePool = sync.Pool{New: func() any { return new(apiResponseScratch) }}

type (
	apiResponseScratch struct {
		bodyTail   io.Reader
		response   apiResponse
		bodyOffset int
		body       [apiResponseReadBufferSize]byte
	}

	apiResponse struct {
		Description string          `json:"description,omitempty"`
		Result      json.RawMessage `json:"result,omitempty"`
		Parameters  struct {
			RetryAfter      int `json:"retry_after,omitempty"`
			MigrateToChatID int `json:"migrate_to_chat_id,omitempty"`
		} `json:"parameters,omitempty"`
		ErrorCode int  `json:"error_code,omitempty"`
		OK        bool `json:"ok"`
	}
)

func (b *Bot) rawRequest(ctx context.Context, method string, params any, dest any) error {
	var requestBody io.Reader = http.NoBody
	var contentType string
	if params != nil && !reflect.ValueOf(params).IsNil() {
		var bodyBuf bytes.Buffer
		form := multipart.NewWriter(&bodyBuf)
		fieldsCount, errFormData := buildRequestForm(form, params)
		if errFormData != nil {
			return fmt.Errorf("error build request form for method %s, %w", method, errFormData)
		}

		if fieldsCount > 0 {
			if errFormClose := form.Close(); errFormClose != nil {
				return fmt.Errorf("error form close for method %s, %w", method, errFormClose)
			}

			requestBody = bytes.NewReader(bodyBuf.Bytes())
			contentType = form.FormDataContentType()
		}
	}

	testPath := ""
	if b.testEnvironment {
		testPath = "test/"
	}

	u := b.url + "/bot" + b.token + "/" + testPath + method

	if b.isDebug && strings.ToLower(method) != "getupdates" {
		requestDebugData, _ := json.Marshal(params)
		b.debugHandler("request url: %s, payload: %s", strings.Replace(u, b.token, "***", 1), requestDebugData)
	}

	req, errRequest := http.NewRequestWithContext(ctx, http.MethodPost, u, requestBody)
	if errRequest != nil {
		return fmt.Errorf("error create request for method %s, %w", method, errRequest)
	}

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	resp, errDo := b.client.Do(req)
	if errDo != nil {
		if netErr, ok := errors.AsType[*url.Error](errDo); ok {
			netErr.URL = strings.ReplaceAll(netErr.URL, b.token, "***")
		}

		return fmt.Errorf("error do request for method %s, %w", method, errDo)
	}

	defer func() {
		if err := resp.Body.Close(); err != nil {
			b.errorsHandler(fmt.Errorf("failed to close response body: %w", err))
		}
	}()

	scratch := apiResponsePool.Get().(*apiResponseScratch)
	r := &scratch.response
	defer func() {
		result := r.Result
		*r = apiResponse{}
		if cap(result) <= maxPooledAPIResultCapacity {
			clear(result[:cap(result)])
			r.Result = result[:0]
		}

		clear(scratch.body[:])
		apiResponsePool.Put(scratch)
	}()

	debug := b.isDebug
	body, errReadBody := scratch.readBody(resp.Body, resp.ContentLength, debug)
	if errReadBody != nil {
		return fmt.Errorf("error read response body for method %s, %w", method, errReadBody)
	}

	errDecode := json.Unmarshal(body, r)
	if errDecode != nil {
		return fmt.Errorf("error decode response body for method %s, %s, %w", method, body, errDecode)
	}

	if !r.OK {
		switch r.ErrorCode {
		case http.StatusForbidden:
			return fmt.Errorf("%w, %s", ErrorForbidden, r.Description)
		case http.StatusBadRequest:
			if r.Parameters.MigrateToChatID != 0 {
				err := &MigrateError{
					Message:         fmt.Sprintf("%s: %s", ErrorBadRequest, r.Description),
					MigrateToChatID: r.Parameters.MigrateToChatID,
				}

				return err
			}

			return fmt.Errorf("%w, %s", ErrorBadRequest, r.Description)
		case http.StatusUnauthorized:
			return fmt.Errorf("%w, %s", ErrorUnauthorized, r.Description)
		case http.StatusNotFound:
			return fmt.Errorf("%w, %s", ErrorNotFound, r.Description)
		case http.StatusConflict:
			return fmt.Errorf("%w, %s", ErrorConflict, r.Description)
		case http.StatusTooManyRequests:
			err := &TooManyRequestsError{
				Message:    fmt.Sprintf("%s, %s", ErrorTooManyRequests, r.Description),
				RetryAfter: r.Parameters.RetryAfter,
			}
			return err
		default:
			return fmt.Errorf("error response from telegram for method %s, %d %s", method, r.ErrorCode, r.Description)
		}
	}

	if debug && !bytes.Equal(r.Result, []byte("[]")) {
		b.debugHandler("response from '%s' with payload '%s'", strings.Replace(u, b.token, "***", 1), body)
	}

	if dest != nil {
		errDecodeDest := json.Unmarshal(r.Result, dest)
		if errDecodeDest != nil {
			return fmt.Errorf("error decode response result for method %s, %w", method, errDecodeDest)
		}
	}

	return nil
}

func (s *apiResponseScratch) readBody(body io.Reader, contentLength int64, retain bool) ([]byte, error) {
	if retain || contentLength > int64(len(s.body)) {
		return io.ReadAll(body)
	}

	read := 0
	for read < len(s.body) {
		n, err := body.Read(s.body[read:])
		read += n
		if err == nil {
			continue
		}

		if err == io.EOF {
			return s.body[:read], nil
		}

		return nil, err
	}

	s.bodyTail = body
	s.bodyOffset = 0
	defer func() { s.bodyTail = nil }()

	return io.ReadAll(s)
}

func (s *apiResponseScratch) Read(p []byte) (int, error) {
	if s.bodyOffset < len(s.body) {
		n := copy(p, s.body[s.bodyOffset:])
		s.bodyOffset += n
		return n, nil
	}

	return s.bodyTail.Read(p)
}
