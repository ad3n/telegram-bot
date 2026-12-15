package bot

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ad3n/telegram-bot/models"
)

const (
	defaultPollTimeout      = time.Minute
	defaultUpdatesChanCap   = 1024
	defaultCheckInitTimeout = time.Second * 5
	defaultWorkers          = 1
)

type (
	HttpClient interface {
		Do(*http.Request) (*http.Response, error)
	}

	ErrorsHandler func(err error)

	DebugHandler func(format string, args ...any)

	Middleware func(next HandlerFunc) HandlerFunc

	HandlerFunc func(ctx context.Context, bot *Bot, update *models.Update)

	MatchFunc func(update *models.Update) bool

	Bot struct {
		client HttpClient

		defaultHandlerFunc HandlerFunc

		errorsHandler ErrorsHandler
		debugHandler  DebugHandler

		updatesRun  *updatesRun
		pollingDone chan struct{}

		url                string
		token              string
		webhookSecretToken string
		usernames          []string

		middlewares []Middleware

		handlers []handler

		allowedUpdates AllowedUpdates

		lastUpdateID int64

		pollTimeout      time.Duration
		shutdownGrace    time.Duration
		workers          int
		checkInitTimeout time.Duration

		updatesChanCap int

		usernameMx sync.RWMutex

		handlersMx       sync.RWMutex
		updatesMx        sync.Mutex
		skipGetMe        bool
		testEnvironment  bool
		notAsyncHandlers bool

		isDebug bool
	}
)

func New(token string, options ...Option) (*Bot, error) {
	if strings.TrimSpace(token) == "" {
		return nil, fmt.Errorf("empty token")
	}

	b := &Bot{
		url:         "https://api.telegram.org",
		token:       token,
		pollTimeout: defaultPollTimeout,
		client: &http.Client{
			Timeout: defaultPollTimeout,
		},
		defaultHandlerFunc: defaultHandler,
		errorsHandler:      defaultErrorsHandler,
		debugHandler:       defaultDebugHandler,
		checkInitTimeout:   defaultCheckInitTimeout,
		workers:            defaultWorkers,

		updatesChanCap: defaultUpdatesChanCap,
	}

	for _, o := range options {
		o(b)
	}

	if b.updatesChanCap < 0 {
		return nil, fmt.Errorf("updates channel capacity must be non-negative")
	}

	if b.shutdownGrace < 0 {
		return nil, fmt.Errorf("shutdown grace must be non-negative")
	}

	ctx, cancel := context.WithTimeout(context.Background(), b.checkInitTimeout)
	defer cancel()

	if !b.skipGetMe {
		_, err := b.GetMe(ctx)
		if err != nil {
			return nil, fmt.Errorf("error call getMe, %w", err)
		}
	}

	return b, nil
}

func (b *Bot) ID() int64 {
	prefix, _, _ := strings.Cut(b.token, ":")
	i, err := strconv.ParseInt(prefix, 10, 64)
	if err != nil {
		return 0
	}

	return i
}

func (b *Bot) SetToken(token string) {
	b.usernameMx.Lock()
	defer b.usernameMx.Unlock()

	previousID := b.ID()
	b.token = token

	if b.ID() != previousID {
		b.usernames = nil
	}
}

func (b *Bot) setUsernames(me *models.BotFullInfo) {
	b.usernameMx.Lock()
	defer b.usernameMx.Unlock()

	if me.ID != b.ID() {
		return
	}

	if len(b.usernames) > 0 && b.usernames[0] == me.Username && slices.Equal(b.usernames[1:], me.ActiveUsernames) {
		return
	}

	b.usernames = make([]string, 1+len(me.ActiveUsernames))
	b.usernames[0] = me.Username
	copy(b.usernames[1:], me.ActiveUsernames)
}

func (b *Bot) botUsernames() []string {
	b.usernameMx.RLock()
	defer b.usernameMx.RUnlock()

	return b.usernames
}

func (b *Bot) Token() string {
	return b.token
}

func (b *Bot) StartWebhook(ctx context.Context) {
	b.start(ctx, true)
}

func (b *Bot) Start(ctx context.Context) {
	b.start(ctx, false)
}

func defaultErrorsHandler(err error) {
	log.Printf("[TGBOT] [ERROR] %v", err)
}

func defaultDebugHandler(format string, args ...any) {
	log.Printf("[TGBOT] [DEBUG] "+format, args...)
}

func defaultHandler(_ context.Context, _ *Bot, update *models.Update) {
	log.Printf("[TGBOT] [UPDATE] %+v", update)
}

func (b *Bot) error(format string, args ...any) {
	b.errorsHandler(fmt.Errorf(format, args...))
}

func True() *bool {
	return new(true)
}

func False() *bool {
	return new(false)
}

func (b *Bot) FileDownloadLink(f *models.File) string {
	return fmt.Sprintf("%s/file/bot%s/%s", b.url, b.token, f.FilePath)
}
