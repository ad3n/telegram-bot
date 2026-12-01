package bot

import (
	"regexp"
	"strings"

	"github.com/ad3n/telegram-bot/models"
)

const (
	HandlerTypeMessageText HandlerType = iota
	HandlerTypeCallbackQueryData
	HandlerTypeCallbackQueryGameShortName
	HandlerTypePhotoCaption
	HandlerTypeInlineQuery
	HandlerTypeWidgetQueryData
	HandlerTypeSharedWidgetQueryData
)

const (
	MatchTypeExact MatchType = iota
	MatchTypePrefix
	MatchTypeContains
	MatchTypeCommand
	MatchTypeCommandStartOnly

	matchTypeRegexp
	matchTypeFunc
)

type (
	HandlerType int

	MatchType int

	handler struct {
		handler     HandlerFunc
		re          *regexp.Regexp
		matchFunc   MatchFunc
		id          string
		pattern     string
		handlerType HandlerType
		matchType   MatchType
	}
)

func (h handler) match(update *models.Update, usernames ...string) bool {
	if h.matchType == matchTypeFunc {
		return h.matchFunc != nil && h.matchFunc(update)
	}

	if update == nil {
		return false
	}

	data, entities, ok := getDataFromUpdate(update, h.handlerType)
	if !ok {
		return false
	}

	switch h.matchType {
	case MatchTypeExact:
		return h.matchExact(data)
	case MatchTypePrefix:
		return h.matchPrefix(data)
	case MatchTypeContains:
		return h.matchContains(data)
	case MatchTypeCommand:
		return h.matchCommand(data, entities, usernames)
	case MatchTypeCommandStartOnly:
		return h.matchCommandStartOnly(data, entities, usernames)
	case matchTypeRegexp:
		return h.matchRegexp(data)
	default:
		return false
	}
}

func getDataFromUpdate(update *models.Update, handlerType HandlerType) (data string, entities []models.MessageEntity, ok bool) {
	switch handlerType {
	case HandlerTypeMessageText:
		if update.Message == nil {
			return "", nil, false
		}

		data = update.Message.Text
		entities = update.Message.Entities
	case HandlerTypeCallbackQueryData:
		if update.CallbackQuery == nil {
			return "", nil, false
		}

		data = update.CallbackQuery.Data
	case HandlerTypeCallbackQueryGameShortName:
		if update.CallbackQuery == nil {
			return "", nil, false
		}

		data = update.CallbackQuery.GameShortName
	case HandlerTypePhotoCaption:
		if update.Message == nil {
			return "", nil, false
		}

		data = update.Message.Caption
		entities = update.Message.CaptionEntities
	case HandlerTypeInlineQuery:
		if update.InlineQuery == nil {
			return "", nil, false
		}

		data = update.InlineQuery.Query
	case HandlerTypeWidgetQueryData:
		if update.WidgetQuery == nil {
			return "", nil, false
		}

		data = update.WidgetQuery.Data
	case HandlerTypeSharedWidgetQueryData:
		if update.SharedWidgetQuery == nil {
			return "", nil, false
		}

		data = update.SharedWidgetQuery.Data
	}

	return data, entities, true
}

func (h handler) matchExact(data string) bool {
	return data == h.pattern
}

func (h handler) matchPrefix(data string) bool {
	return strings.HasPrefix(data, h.pattern)
}

func (h handler) matchContains(data string) bool {
	return strings.Contains(data, h.pattern)
}

func (h handler) matchRegexp(data string) bool {
	return h.re != nil && h.re.MatchString(data)
}

func extractCommand(data string, entity models.MessageEntity) (string, bool) {
	if entity.Offset < 0 || entity.Offset > len(data) || entity.Length <= 1 || entity.Length > len(data)-entity.Offset {
		return "", false
	}

	from, ok := utf16Index(data, entity.Offset)
	if !ok {
		return "", false
	}

	to, ok := utf16Index(data[from:], entity.Length)
	if !ok {
		return "", false
	}

	return data[from+1 : from+to], true
}

func utf16Index(s string, n int) (int, bool) {
	units := 0
	for i, r := range s {
		if units >= n {
			return i, units == n
		}

		units++
		if r > 0xFFFF {
			units++
		}
	}

	return len(s), units == n
}

func (h handler) matchCommand(data string, entities []models.MessageEntity, usernames []string) bool {
	for _, e := range entities {
		if e.Type == models.MessageEntityTypeBotCommand {
			command, ok := extractCommand(data, e)
			if ok && h.isCommand(command, usernames) {
				return true
			}
		}
	}

	return false
}

func (h handler) matchCommandStartOnly(data string, entities []models.MessageEntity, usernames []string) bool {
	for _, e := range entities {
		if e.Type == models.MessageEntityTypeBotCommand && e.Offset == 0 {
			command, ok := extractCommand(data, e)
			if ok && h.isCommand(command, usernames) {
				return true
			}
		}
	}

	return false
}

func (h handler) isCommand(command string, usernames []string) bool {
	if command == h.pattern {
		return true
	}

	name, target, addressed := strings.Cut(command, "@")
	if !addressed || target == "" || h.pattern == "" || name != h.pattern {
		return false
	}

	for _, username := range usernames {
		if strings.EqualFold(target, username) {
			return true
		}
	}

	return false
}

func (b *Bot) RegisterHandlerMatchFunc(matchFunc MatchFunc, f HandlerFunc, m ...Middleware) string {
	b.handlersMx.Lock()
	defer b.handlersMx.Unlock()

	id := RandomString(16)

	h := handler{
		id:        id,
		matchType: matchTypeFunc,
		matchFunc: matchFunc,
		handler:   applyMiddlewares(f, m...),
	}

	b.handlers = append(b.handlers, h)

	return id
}

func (b *Bot) RegisterHandlerRegexp(handlerType HandlerType, re *regexp.Regexp, f HandlerFunc, m ...Middleware) string {
	b.handlersMx.Lock()
	defer b.handlersMx.Unlock()

	id := RandomString(16)

	h := handler{
		id:          id,
		handlerType: handlerType,
		matchType:   matchTypeRegexp,
		re:          re,
		handler:     applyMiddlewares(f, m...),
	}

	b.handlers = append(b.handlers, h)

	return id
}

func (b *Bot) RegisterHandlerInlineQuery(f HandlerFunc, m ...Middleware) string {
	return b.RegisterHandler(HandlerTypeInlineQuery, "", MatchTypePrefix, f, m...)
}

func (b *Bot) RegisterHandler(handlerType HandlerType, pattern string, matchType MatchType, f HandlerFunc, m ...Middleware) string {
	b.handlersMx.Lock()
	defer b.handlersMx.Unlock()

	id := RandomString(16)

	h := handler{
		id:          id,
		handlerType: handlerType,
		matchType:   matchType,
		pattern:     pattern,
		handler:     applyMiddlewares(f, m...),
	}

	b.handlers = append(b.handlers, h)

	return id
}

func (b *Bot) UnregisterHandler(id string) {
	b.handlersMx.Lock()
	defer b.handlersMx.Unlock()

	for i, h := range b.handlers {
		if h.id == id {
			copy(b.handlers[i:], b.handlers[i+1:])
			last := len(b.handlers) - 1
			b.handlers[last] = handler{}
			b.handlers = b.handlers[:last]
			return
		}
	}
}
