package bot

import (
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/ad3n/telegram-bot/models"
)

var (
	benchmarkString string

	benchmarkMatch bool
)

type readOnlyAttachment struct {
	reader strings.Reader
}

func (r *readOnlyAttachment) Read(p []byte) (int, error) {
	return r.reader.Read(p)
}

func BenchmarkHandlerRegexp(b *testing.B) {
	h := handler{handlerType: HandlerTypeMessageText, matchType: matchTypeRegexp, re: regexp.MustCompile(`^/start`)}
	upd := &models.Update{Message: &models.Message{Text: "/start hello world"}}
	b.ReportAllocs()
	for b.Loop() {
		benchmarkMatch = h.match(upd)
	}
}

func BenchmarkEscapeMarkdown(b *testing.B) {
	for _, s := range []string{"hello world telegram bot", "hello *world* telegram_bot!", "こんにちは世界🙂", `already \*escaped\*`, "\xff*\xfe"} {
		b.Run(s, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				benchmarkString = EscapeMarkdown(s)
			}
		})
	}
}

func BenchmarkRequestForm(b *testing.B) {
	for name, params := range map[string]any{
		"message": &SendMessageParams{ChatID: int64(123), Text: "hello world"},
		"media": &SendMediaGroupParams{ChatID: int64(123), Media: []models.InputMedia{
			&models.InputMediaPhoto{Media: "first", Caption: "one"},
			&models.InputMediaPhoto{Media: "second", Caption: "two"},
			&models.InputMediaPhoto{Media: "third", Caption: "three"},
		}},
	} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				w := multipart.NewWriter(io.Discard)
				if _, err := buildRequestForm(w, params); err != nil {
					b.Fatal(err)
				}

				if err := w.Close(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkProcessUpdate(b *testing.B) {
	bot := &Bot{defaultHandlerFunc: func(context.Context, *Bot, *models.Update) {}, notAsyncHandlers: true}
	upd := &models.Update{}
	ctx := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		bot.ProcessUpdate(ctx, upd)
	}
}

func TestEscapeMarkdownNoAllocation(t *testing.T) {
	for _, s := range []string{"hello world", "こんにちは🙂", ""} {
		if n := testing.AllocsPerRun(100, func() { benchmarkString = EscapeMarkdown(s) }); n != 0 {
			t.Fatalf("EscapeMarkdown(%q): %v allocations", s, n)
		}

		if n := testing.AllocsPerRun(100, func() { benchmarkString = EscapeMarkdownUnescaped(s) }); n != 0 {
			t.Fatalf("EscapeMarkdownUnescaped(%q): %v allocations", s, n)
		}
	}
}

func TestRegexHandlerNoAllocation(t *testing.T) {
	h := handler{handlerType: HandlerTypeMessageText, matchType: matchTypeRegexp, re: regexp.MustCompile(`^/start`)}
	upd := &models.Update{Message: &models.Message{Text: "/start hello"}}
	if n := testing.AllocsPerRun(100, func() { benchmarkMatch = h.match(upd) }); n != 0 {
		t.Fatalf("regex handler: %v allocations", n)
	}
}

func BenchmarkBotID(b *testing.B) {
	bot := &Bot{token: "123456:token"}
	b.ReportAllocs()
	for b.Loop() {
		bot.ID()
	}
}

func TestBotIDNoAllocation(t *testing.T) {
	bot := &Bot{token: "123456:token"}
	if n := testing.AllocsPerRun(100, func() { bot.ID() }); n != 0 {
		t.Fatalf("ID: %v allocations", n)
	}
}

func BenchmarkRawRequestGetMe(b *testing.B) {
	bot := &Bot{
		token:  "123456:token",
		client: fixedAPIResponse(`{"ok":true,"result":{"id":123456,"is_bot":true,"first_name":"Bot","username":"bot"}}`),
	}
	ctx := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		if _, err := bot.GetMe(ctx); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkValidateWebAppInitData(b *testing.B) {
	query := signWebAppQuery(testWebAppToken, fullWebAppPairs())
	b.ReportAllocs()
	for b.Loop() {
		if _, err := ValidateWebAppInitData(query, testWebAppToken); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRequestFormUpload(b *testing.B) {
	data := strings.Repeat("x", 8<<10)
	var source readOnlyAttachment
	params := &SendPhotoParams{
		ChatID: int64(123),
		Photo:  &models.InputFileUpload{Filename: "photo.jpg", Data: &source},
	}
	b.ReportAllocs()
	for b.Loop() {
		source.reader.Reset(data)
		form := multipart.NewWriter(io.Discard)
		if _, err := buildRequestForm(form, params); err != nil {
			b.Fatal(err)
		}

		if err := form.Close(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRawRequestSendMessage(b *testing.B) {
	bot := &Bot{
		token:  "123456:token",
		client: fixedAPIResponse(`{"ok":true,"result":{"message_id":1}}`),
	}
	ctx := context.Background()
	params := &SendMessageParams{ChatID: int64(123), Text: "hello world"}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := bot.SendMessage(ctx, params); err != nil {
			b.Fatal(err)
		}
	}
}

func TestBotUnchangedUsernamesNoAllocation(t *testing.T) {
	bot := &Bot{token: "123456:token"}
	me := &models.BotFullInfo{ID: 123456, Username: "bot", ActiveUsernames: []string{"alias"}}
	bot.setUsernames(me)
	snapshot := bot.botUsernames()

	if allocs := testing.AllocsPerRun(100, func() { bot.setUsernames(me) }); allocs != 0 {
		t.Fatalf("unchanged usernames: %v allocations", allocs)
	}

	me.ActiveUsernames[0] = "new_alias"
	bot.setUsernames(me)
	me.ActiveUsernames[0] = "changed_by_caller"

	if got := bot.botUsernames(); len(got) != 2 || got[0] != "bot" || got[1] != "new_alias" {
		t.Fatalf("current usernames = %q", got)
	}

	if len(snapshot) != 2 || snapshot[1] != "alias" {
		t.Fatalf("prior username snapshot changed to %q", snapshot)
	}
}

func BenchmarkRawRequestLargeResponse(b *testing.B) {
	body := `{"ok":true,"result":"` + strings.Repeat("x", 256<<10) + `"}`
	for _, size := range []struct {
		name          string
		contentLength int64
	}{
		{"known-length", int64(len(body))},
		{"unknown-length", -1},
	} {
		b.Run(size.name, func(b *testing.B) {
			client := getUpdatesClientFunc(func(req *http.Request) (*http.Response, error) {
				resp, err := fixedAPIResponse(body).Do(req)
				resp.ContentLength = size.contentLength
				return resp, err
			})
			bot := &Bot{token: "123456:token", client: client}
			ctx := context.Background()
			b.ReportAllocs()
			for b.Loop() {
				var result string
				if err := bot.rawRequest(ctx, "getLargeResult", nil, &result); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkPollingEmptyBatch(b *testing.B) {
	var cancel context.CancelFunc
	poll := 0
	client := getUpdatesClientFunc(func(*http.Request) (*http.Response, error) {
		poll++
		if poll%100 == 0 {
			cancel()
		}

		return fixedAPIResponse(`{"ok":true,"result":[]}`).Do(nil)
	})
	bot := &Bot{token: "123456:token", client: client, pollTimeout: time.Minute}
	b.ReportAllocs()
	for b.Loop() {
		var ctx context.Context
		ctx, cancel = context.WithCancel(context.Background())
		bot.getUpdates(ctx, nil)
		cancel()
	}
}
