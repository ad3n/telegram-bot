package bot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ad3n/telegram-bot/models"
)

type (
	clientMock struct {
		requestURI string
		gotReq     *http.Request
	}

	fixedAPIResponse string
)

func (body fixedAPIResponse) Do(*http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(string(body))),
	}, nil
}

func TestRawRequestResponseIsolation(t *testing.T) {
	ctx := context.Background()
	b := &Bot{token: "123456:token"}
	for range 20 {
		b.client = fixedAPIResponse(`{"ok":true,"result":{"id":123456}}`)
		var first json.RawMessage
		if err := b.rawRequest(ctx, "getMe", nil, &first); err != nil {
			t.Fatal(err)
		}

		b.client = fixedAPIResponse(`{"result":{"id":2}}`)
		if err := b.rawRequest(ctx, "getMe", nil, nil); err == nil {
			t.Fatal("response with omitted ok flag succeeded")
		}

		b.client = fixedAPIResponse(`{"ok":false,"error_code":429,"description":"slow down","parameters":{"retry_after":23}}`)
		var rateLimit *TooManyRequestsError
		if err := b.rawRequest(ctx, "getMe", nil, nil); !errors.As(err, &rateLimit) || rateLimit.RetryAfter != 23 {
			t.Fatalf("expected retry_after 23, got %v", err)
		}

		b.client = fixedAPIResponse(`{"ok":false,"error_code":429}`)
		if err := b.rawRequest(ctx, "getMe", nil, nil); !errors.As(err, &rateLimit) || rateLimit.RetryAfter != 0 {
			t.Fatalf("expected omitted retry_after to yield zero, got %v", err)
		}

		b.client = fixedAPIResponse(`{"ok":true,"result":{"id":2}}`)
		if err := b.rawRequest(ctx, "getMe", nil, nil); err != nil {
			t.Fatal(err)
		}

		b.client = fixedAPIResponse(`{"ok":true}`)
		var missing json.RawMessage
		if err := b.rawRequest(ctx, "getMe", nil, &missing); err == nil {
			t.Fatal("response with omitted result decoded successfully")
		}

		if string(first) != `{"id":123456}` {
			t.Fatalf("retained result changed to %s", first)
		}
	}
}

func (c *clientMock) Do(req *http.Request) (*http.Response, error) {
	c.requestURI = req.URL.RequestURI()
	c.gotReq = req
	resp := http.Response{
		StatusCode: 200,
		Body:       io.NopCloser(strings.NewReader(`{"ok":true}`)),
	}
	return &resp, nil
}

func Test_rawRequest_url(t *testing.T) {
	cm := &clientMock{}
	b := &Bot{
		token:  "XXX",
		client: cm,
	}

	err := b.rawRequest(context.Background(), "foo", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cm.requestURI != "/botXXX/foo" {
		t.Fatalf("unexpected requestURI: %s", cm.requestURI)
	}
}

func Test_rawRequest_url_testEnv(t *testing.T) {
	cm := &clientMock{}
	b := &Bot{
		token:           "XXX",
		client:          cm,
		testEnvironment: true,
	}

	err := b.rawRequest(context.Background(), "foo", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cm.requestURI != "/botXXX/test/foo" {
		t.Fatalf("unexpected requestURI: %s", cm.requestURI)
	}
}

func Test_rawRequest_setsGetBody(t *testing.T) {
	cm := &clientMock{}
	b := &Bot{token: "XXX", client: cm}

	err := b.rawRequest(context.Background(), "sendMessage", &SendMessageParams{
		ChatID: 123,
		Text:   "hello",
	}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	req := cm.gotReq
	if req == nil {
		t.Fatal("clientMock didn't observe a request")
	}

	if req.GetBody == nil {
		t.Fatal("Request.GetBody is nil — http2.Transport cannot retry on GOAWAY")
	}

	if req.ContentLength <= 0 {
		t.Fatalf("Request.ContentLength is %d, expected > 0", req.ContentLength)
	}

	original, err := io.ReadAll(req.Body)
	if err != nil {
		t.Fatalf("read original body: %v", err)
	}

	if int64(len(original)) != req.ContentLength {
		t.Fatalf("body length %d != ContentLength %d", len(original), req.ContentLength)
	}

	for i := range 2 {
		rc, err := req.GetBody()
		if err != nil {
			t.Fatalf("GetBody call %d returned error: %v", i, err)
		}

		replay, err := io.ReadAll(rc)
		if err != nil {
			t.Fatalf("read replayed body call %d: %v", i, err)
		}

		if err := rc.Close(); err != nil {
			t.Fatalf("close replayed body call %d: %v", i, err)
		}

		if !bytes.Equal(original, replay) {
			t.Fatalf("replayed body call %d differs from original (lens %d vs %d)",
				i, len(replay), len(original))
		}
	}

	if !bytes.Contains(original, []byte(`name="chat_id"`)) {
		t.Errorf("body missing chat_id field")
	}

	if !bytes.Contains(original, []byte(`name="text"`)) {
		t.Errorf("body missing text field")
	}

	if !bytes.Contains(original, []byte("hello")) {
		t.Errorf("body missing text value")
	}
}

func Test_rawRequest_noBodyWithoutFields(t *testing.T) {
	type emptyParams struct {
		A string `json:"a,omitempty"`
	}

	cases := []struct {
		name   string
		params any
	}{
		{"nil params", nil},
		{"typed nil params", (*emptyParams)(nil)},
		{"all fields omitted", &emptyParams{}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cm := &clientMock{}
			b := &Bot{token: "XXX", client: cm}

			if requestErr := b.rawRequest(context.Background(), "getMe", c.params, nil); requestErr != nil {
				t.Fatalf("unexpected error: %v", requestErr)
			}

			req := cm.gotReq
			if got := req.Header.Get("Content-Type"); got != "" {
				t.Fatalf("expected no Content-Type, got %q", got)
			}

			if req.ContentLength != 0 {
				t.Fatalf("expected ContentLength 0, got %d", req.ContentLength)
			}

			if req.Body != http.NoBody {
				t.Fatalf("expected http.NoBody, got %T", req.Body)
			}
		})
	}
}

func Test_rawRequest_customMarshalAndInputMediaFieldsCount(t *testing.T) {
	cases := []struct {
		name   string
		params any
		part   string
	}{
		{
			"custom marshal field",
			&struct {
				Scope *models.BotCommandScopeDefault `json:"scope,omitempty"`
			}{Scope: &models.BotCommandScopeDefault{}},
			`name="scope"`,
		},
		{
			"custom marshal behind interface",
			&struct {
				Scope models.BotCommandScope `json:"scope,omitempty"`
			}{Scope: &models.BotCommandScopeDefault{}},
			`name="scope"`,
		},
		{
			"input media field",
			&struct {
				Media *models.InputMediaPhoto `json:"media,omitempty"`
			}{Media: &models.InputMediaPhoto{Media: "file_id"}},
			`name="media"`,
		},
		{
			"input media behind interface",
			&struct {
				Media models.InputMedia `json:"media,omitempty"`
			}{Media: &models.InputMediaPhoto{Media: "file_id"}},
			`name="media"`,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cm := &clientMock{}
			b := &Bot{token: "XXX", client: cm}

			if requestErr := b.rawRequest(context.Background(), "editMessageMedia", c.params, nil); requestErr != nil {
				t.Fatalf("unexpected error: %v", requestErr)
			}

			req := cm.gotReq
			if got := req.Header.Get("Content-Type"); !strings.HasPrefix(got, "multipart/form-data") {
				t.Fatalf("expected a multipart Content-Type, got %q", got)
			}

			body, readErr := io.ReadAll(req.Body)
			if readErr != nil {
				t.Fatal(readErr)
			}

			if !bytes.Contains(body, []byte(c.part)) {
				t.Fatalf("body must contain %s, got:\n%s", c.part, body)
			}
		})
	}
}
