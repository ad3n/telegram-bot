package bot

import (
	"crypto/hmac"
	"encoding/json"
	"math/rand"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	letterBytes   = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	letterIdxBits = 6
	letterIdxMask = 1<<letterIdxBits - 1
	letterIdxMax  = 63 / letterIdxBits
)

var (
	randSrc = rand.NewSource(time.Now().UnixNano())

	randSrcMx sync.Mutex
)

type (
	WebAppUser struct {
		FirstName             string `json:"first_name"`
		LastName              string `json:"last_name"`
		Username              string `json:"username"`
		LanguageCode          string `json:"language_code"`
		PhotoURL              string `json:"photo_url"`
		ID                    int64  `json:"id"`
		IsBot                 bool   `json:"is_bot"`
		IsPremium             bool   `json:"is_premium"`
		AddedToAttachmentMenu bool   `json:"added_to_attachment_menu"`
		AllowsWriteToPM       bool   `json:"allows_write_to_pm"`
	}
)

func EscapeMarkdown(s string) string {
	return escapeMarkdown(s, false)
}

func EscapeMarkdownUnescaped(s string) string {
	return escapeMarkdown(s, true)
}

func escapeMarkdown(s string, preserveEscapes bool) string {
	prefix := markdownPlainPrefix(s)
	tail := s[prefix:]
	size := prefix
	escaped := false
	changed := false
	for i, r := range tail {
		size += utf8.RuneLen(r)
		if r == utf8.RuneError && tail[i] >= utf8.RuneSelf {
			_, width := utf8.DecodeRuneInString(tail[i:])
			changed = changed || width == 1
		}

		if preserveEscapes && r == '\\' {
			escaped = !escaped
			continue
		}

		if !escaped && markdownNeedsEscape(r) {
			size++
			changed = true
		}

		escaped = false
	}

	if !changed {
		return s
	}

	var result strings.Builder
	result.Grow(size)
	if prefix != 0 {
		result.WriteString(s[:prefix])
	}

	escaped = false
	start := 0
	for i, r := range tail {
		if preserveEscapes && r == '\\' {
			escaped = !escaped
			continue
		}

		if !escaped && markdownNeedsEscape(r) {
			result.WriteString(tail[start:i])
			result.WriteByte('\\')
			start = i
		}

		if r == utf8.RuneError {
			_, width := utf8.DecodeRuneInString(tail[i:])
			if width == 1 {
				result.WriteString(tail[start:i])
				result.WriteRune(utf8.RuneError)
				start = i + 1
			}
		}

		escaped = false
	}

	result.WriteString(tail[start:])

	return result.String()
}

func markdownNeedsEscape(r rune) bool {
	switch r {
	case '\\', '_', '*', '[', ']', '(', ')', '~', '`', '>', '#', '+', '-', '=', '|', '{', '}', '.', '!':
		return true
	}

	return false
}

func RandomString(n int) string {
	b := make([]byte, n)

	randSrcMx.Lock()
	ch := randSrc.Int63()
	randSrcMx.Unlock()
	for i, remain := n-1, letterIdxMax; i >= 0; {
		if remain == 0 {
			randSrcMx.Lock()
			ch, remain = randSrc.Int63(), letterIdxMax
			randSrcMx.Unlock()
		}

		if idx := int(ch & letterIdxMask); idx < len(letterBytes) {
			b[i] = letterBytes[idx]
			i--
		}

		ch >>= letterIdxBits
		remain--
	}

	return string(b)
}

func ValidateWebappRequest(values url.Values, token string) (user *WebAppUser, ok bool) {
	fields := prepareWebAppRequest(values, token)
	if fields == nil {
		return nil, false
	}

	expected := webAppHMAC(token, webAppDataCheckString(fields, false))
	if !hmac.Equal([]byte(expected), []byte(values.Get("hash"))) {
		return nil, false
	}

	var u WebAppUser
	if v, ok := fields["user"]; ok {
		if err := json.Unmarshal([]byte(v), &u); err != nil {
			return nil, false
		}
	}

	return &u, true
}

func prepareWebAppRequest(values url.Values, token string) map[string]string {
	if token == "" {
		return nil
	}

	fields := make(map[string]string, len(values))
	for k, v := range values {
		if k == "hash" {
			continue
		}

		if len(v) == 0 || !isUnambiguousWebAppField(k, v[0]) {
			return nil
		}

		fields[k] = v[0]
	}

	return fields
}
