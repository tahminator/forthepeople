package google

import (
	"net/url"
	"regexp"
	"strings"

	calendarapi "google.golang.org/api/calendar/v3"
)

const videoEntryPoint = "video"

var meetingURLPattern = regexp.MustCompile(`https://(?:meet\.google\.com/[a-zA-Z0-9_-]+|(?:[a-zA-Z0-9-]+\.)?zoom\.us/[jw]/[a-zA-Z0-9?=&_-]+|teams\.microsoft\.com/l/meetup-join/[^\s<>"]+|teams\.live\.com/meet/[^\s<>"]+)`)

func conferenceURL(item *calendarapi.Event) string {
	if valid := validateHTTPURL(item.HangoutLink); valid != "" {
		return valid
	}

	if item.ConferenceData != nil {
		for _, entry := range item.ConferenceData.EntryPoints {
			if entry == nil || entry.EntryPointType != videoEntryPoint {
				continue
			}

			if valid := validateHTTPURL(entry.Uri); valid != "" {
				return valid
			}
		}
	}

	for _, text := range []string{item.Location, item.Description} {
		if found := extractMeetingURL(text); found != "" {
			return found
		}
	}

	return ""
}

func extractMeetingURL(text string) string {
	match := meetingURLPattern.FindString(text)
	if match == "" {
		return ""
	}

	match = strings.TrimRight(match, `.,)>;"'`)

	return validateHTTPURL(match)
}

func validateHTTPURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}

	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Host == "" {
		return ""
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return ""
	}

	return parsed.String()
}
