package service

import (
	"regexp"
	"strings"
	"time"

	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

const subjectThreadWindow = 30 * 24 * time.Hour

var subjectPrefixPattern = regexp.MustCompile(`^\s*((re|fwd?|aw|sv)\s*:\s*)+`)

func NormalizeSubject(subject string) string {
	lowered := strings.ToLower(subject)

	return strings.Trim(subjectPrefixPattern.ReplaceAllString(lowered, ""), " ")
}

type subjectKey struct {
	key string
	at  time.Time
}

type threadKeys struct {
	messageIDs map[string]string
	subjects   map[string]subjectKey
}

func newThreadKeys() threadKeys {
	return threadKeys{messageIDs: map[string]string{}, subjects: map[string]subjectKey{}}
}

func (k threadKeys) byMessageIDs(ids []string) (string, bool) {
	for _, id := range ids {
		if key, ok := k.messageIDs[id]; ok {
			return key, true
		}
	}

	return "", false
}

func (k threadKeys) bySubject(subject string, at time.Time) (string, bool) {
	if subject == "" {
		return "", false
	}

	known, ok := k.subjects[subject]
	if !ok {
		return "", false
	}

	gap := at.Sub(known.at)
	if gap < 0 {
		gap = -gap
	}

	return known.key, gap <= subjectThreadWindow
}

func (k threadKeys) remember(remote mail.RemoteMessage, key string) {
	if remote.MessageIDHeader != nil && *remote.MessageIDHeader != "" {
		k.messageIDs[*remote.MessageIDHeader] = key
	}

	if subject := NormalizeSubject(remote.Subject); subject != "" {
		k.subjects[subject] = subjectKey{key: key, at: remote.ReceivedAt}
	}
}
