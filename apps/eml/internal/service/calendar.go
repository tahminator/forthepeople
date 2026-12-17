package service

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
)

var meetingURLPattern = regexp.MustCompile(`https://(?:meet\.google\.com/[a-zA-Z0-9_-]+|(?:[a-zA-Z0-9-]+\.)?zoom\.us/[jw]/[a-zA-Z0-9?=&_-]+|teams\.microsoft\.com/l/meetup-join/[^\s<>"]+|teams\.live\.com/meet/[^\s<>"]+)`)

var windowsTimezones = map[string]string{
	"UTC":                          "UTC",
	"Eastern Standard Time":        "America/New_York",
	"Central Standard Time":        "America/Chicago",
	"Mountain Standard Time":       "America/Denver",
	"Pacific Standard Time":        "America/Los_Angeles",
	"GMT Standard Time":            "Europe/London",
	"W. Europe Standard Time":      "Europe/Berlin",
	"Central Europe Standard Time": "Europe/Budapest",
	"Romance Standard Time":        "Europe/Paris",
	"Tokyo Standard Time":          "Asia/Tokyo",
	"India Standard Time":          "Asia/Kolkata",
	"AUS Eastern Standard Time":    "Australia/Sydney",
}

var frequencyLabels = map[string][2]string{
	"DAILY":   {"Repeats daily", "days"},
	"WEEKLY":  {"Repeats weekly", "weeks"},
	"MONTHLY": {"Repeats monthly", "months"},
	"YEARLY":  {"Repeats yearly", "years"},
}

var rruleDayNames = map[string]string{
	"MO": "Mon",
	"TU": "Tue",
	"WE": "Wed",
	"TH": "Thu",
	"FR": "Fri",
	"SA": "Sat",
	"SU": "Sun",
}

type icsProperty struct {
	name   string
	params map[string]string
	value  string
}

type parsedCalendarEvent struct {
	event             domain.CalendarEvent
	seenEvent         bool
	hasEnd            bool
	duration          string
	xGoogleConference string
	conference        string
	eventURL          string
}

func ParseCalendarEvent(ics string) *domain.CalendarEvent {
	if strings.TrimSpace(ics) == "" {
		return nil
	}

	var stack []string
	var state parsedCalendarEvent

	doneEvent := false

	for _, line := range unfoldCalendar(ics) {
		if strings.TrimSpace(line) == "" {
			continue
		}

		prop, ok := parseICSLine(line)
		if !ok {
			continue
		}

		if prop.name == "BEGIN" {
			component := strings.ToUpper(strings.TrimSpace(prop.value))
			stack = append(stack, component)

			if component == "VEVENT" && !doneEvent {
				state.seenEvent = true
			}

			continue
		}

		if prop.name == "END" {
			component := strings.ToUpper(strings.TrimSpace(prop.value))
			if component == "VEVENT" && state.seenEvent && !doneEvent {
				doneEvent = true
			}

			if len(stack) > 0 && stack[len(stack)-1] == component {
				stack = stack[:len(stack)-1]
			}

			continue
		}

		if len(stack) == 1 && stack[0] == "VCALENDAR" && prop.name == "METHOD" {
			state.event.Method = strings.ToUpper(strings.TrimSpace(prop.value))

			continue
		}

		if !doneEvent && len(stack) >= 2 && stack[len(stack)-1] == "VEVENT" {
			applyEventProperty(&state, prop)
		}
	}

	if !state.seenEvent || state.event.Start.IsZero() {
		return nil
	}

	finalizeCalendarEvent(&state)

	return &state.event
}

func applyEventProperty(state *parsedCalendarEvent, prop icsProperty) {
	switch prop.name {
	case "UID":
		state.event.UID = strings.TrimSpace(unescapeICS(prop.value))
	case "SUMMARY":
		state.event.Summary = strings.TrimSpace(unescapeICS(prop.value))
	case "DESCRIPTION":
		state.event.Description = strings.TrimSpace(unescapeICS(prop.value))
	case "LOCATION":
		state.event.Location = strings.TrimSpace(unescapeICS(prop.value))
	case "STATUS":
		state.event.Status = strings.ToUpper(strings.TrimSpace(prop.value))
	case "URL":
		state.eventURL = strings.TrimSpace(prop.value)
	case "X-GOOGLE-CONFERENCE":
		state.xGoogleConference = strings.TrimSpace(prop.value)
	case "CONFERENCE":
		state.conference = strings.TrimSpace(prop.value)
	case "RRULE":
		state.event.IsRecurring = true
		state.event.Recurrence = formatRecurrence(prop.value)
	case "DURATION":
		state.duration = strings.TrimSpace(prop.value)
	case "DTSTART":
		parsed, allDay, timezone, ok := parseICSTime(prop.value, prop.params)
		if ok {
			state.event.Start = parsed
			state.event.AllDay = allDay
			if timezone != "" {
				state.event.Timezone = timezone
			}
		}
	case "DTEND":
		parsed, _, timezone, ok := parseICSTime(prop.value, prop.params)
		if ok {
			state.event.End = parsed
			state.hasEnd = true
			if state.event.Timezone == "" && timezone != "" {
				state.event.Timezone = timezone
			}
		}
	case "ORGANIZER":
		email := stripMailto(prop.value)
		name := strings.TrimSpace(unescapeICS(prop.params["CN"]))
		if email != "" || name != "" {
			state.event.Organizer = &domain.Address{Name: name, Email: email}
		}
	case "ATTENDEE":
		email := stripMailto(prop.value)
		name := strings.TrimSpace(unescapeICS(prop.params["CN"]))
		if email == "" && name == "" {
			return
		}

		state.event.Attendees = append(state.event.Attendees, domain.CalendarAttendee{
			Name:     name,
			Email:    email,
			Status:   mapPartstat(prop.params["PARTSTAT"]),
			Optional: strings.EqualFold(prop.params["ROLE"], "OPT-PARTICIPANT"),
		})
	}
}

func finalizeCalendarEvent(state *parsedCalendarEvent) {
	if !state.hasEnd && !state.event.Start.IsZero() {
		if dur, ok := parseICSDuration(state.duration); ok {
			state.event.End = state.event.Start.Add(dur)
		} else if state.event.AllDay {
			state.event.End = state.event.Start.AddDate(0, 0, 1)
		} else {
			state.event.End = state.event.Start
		}
	}

	if state.event.Attendees == nil {
		state.event.Attendees = []domain.CalendarAttendee{}
	}

	state.event.ConferenceURL = pickConferenceURL(
		state.xGoogleConference,
		state.conference,
		state.event.Location,
		state.event.Description,
		state.eventURL,
	)
}

func pickConferenceURL(xGoogle, conference, location, description, eventURL string) string {
	for _, candidate := range []string{xGoogle, conference} {
		if valid := validateHTTPURL(candidate); valid != "" {
			return valid
		}
	}

	for _, text := range []string{location, description, eventURL} {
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

func unfoldCalendar(raw string) []string {
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	normalized = strings.ReplaceAll(normalized, "\n ", "")
	normalized = strings.ReplaceAll(normalized, "\n\t", "")

	return strings.Split(normalized, "\n")
}

func parseICSLine(line string) (icsProperty, bool) {
	colon := indexOutsideQuotes(line, ':')
	if colon <= 0 {
		return icsProperty{}, false
	}

	header := line[:colon]
	value := line[colon+1:]

	segments := splitOutsideQuotes(header, ';')
	name := strings.ToUpper(strings.TrimSpace(segments[0]))
	if name == "" {
		return icsProperty{}, false
	}

	params := make(map[string]string, len(segments)-1)

	for _, rawParam := range segments[1:] {
		eq := strings.IndexByte(rawParam, '=')
		if eq <= 0 {
			continue
		}

		key := strings.ToUpper(strings.TrimSpace(rawParam[:eq]))
		val := strings.TrimSpace(rawParam[eq+1:])
		if len(val) >= 2 && val[0] == '"' && val[len(val)-1] == '"' {
			val = val[1 : len(val)-1]
		}

		params[key] = val
	}

	return icsProperty{name: name, params: params, value: value}, true
}

func indexOutsideQuotes(text string, target byte) int {
	inQuotes := false

	for i := 0; i < len(text); i++ {
		if text[i] == '"' {
			inQuotes = !inQuotes
			continue
		}

		if !inQuotes && text[i] == target {
			return i
		}
	}

	return -1
}

func splitOutsideQuotes(text string, sep byte) []string {
	var parts []string

	inQuotes := false
	start := 0

	for i := 0; i < len(text); i++ {
		if text[i] == '"' {
			inQuotes = !inQuotes
			continue
		}

		if !inQuotes && text[i] == sep {
			parts = append(parts, text[start:i])
			start = i + 1
		}
	}

	return append(parts, text[start:])
}

func unescapeICS(value string) string {
	if !strings.ContainsRune(value, '\\') {
		return value
	}

	var builder strings.Builder

	builder.Grow(len(value))

	for i := 0; i < len(value); i++ {
		if value[i] != '\\' || i+1 >= len(value) {
			builder.WriteByte(value[i])

			continue
		}

		i++

		switch value[i] {
		case 'n', 'N':
			builder.WriteByte('\n')
		case '\\', ',', ';':
			builder.WriteByte(value[i])
		default:
			builder.WriteByte('\\')
			builder.WriteByte(value[i])
		}
	}

	return builder.String()
}

func parseICSTime(raw string, params map[string]string) (parsed time.Time, allDay bool, timezone string, ok bool) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return time.Time{}, false, "", false
	}

	if strings.EqualFold(params["VALUE"], "DATE") || (len(value) == 8 && !strings.Contains(value, "T")) {
		dateValue, err := time.Parse("20060102", value)
		if err != nil {
			return time.Time{}, false, "", false
		}

		return dateValue.UTC(), true, "", true
	}

	if strings.HasSuffix(value, "Z") {
		utcTime, err := time.Parse("20060102T150405Z", value)
		if err != nil {
			return time.Time{}, false, "", false
		}

		return utcTime.UTC(), false, "UTC", true
	}

	tzid := strings.TrimSpace(params["TZID"])
	loc := loadICSLocation(tzid)

	localTime, err := time.ParseInLocation("20060102T150405", value, loc)
	if err != nil {
		return time.Time{}, false, "", false
	}

	if tzid == "" {
		return localTime, false, "", true
	}

	return localTime, false, loc.String(), true
}

func loadICSLocation(tzid string) *time.Location {
	if tzid == "" || tzid == "Local" {
		return time.UTC
	}

	if loc, err := time.LoadLocation(tzid); err == nil {
		return loc
	}

	if mapped, ok := windowsTimezones[tzid]; ok {
		if loc, err := time.LoadLocation(mapped); err == nil {
			return loc
		}
	}

	return time.UTC
}

func parseICSDuration(raw string) (time.Duration, bool) {
	value := strings.TrimSpace(raw)
	if value == "" || !strings.HasPrefix(value, "P") {
		return 0, false
	}

	value = value[1:]
	datePart, timePart, hasTime := strings.Cut(value, "T")

	var total time.Duration

	if datePart != "" {
		parsed, ok := parseDurationSegment(datePart, false)
		if !ok {
			return 0, false
		}

		total += parsed
	}

	if hasTime && timePart != "" {
		parsed, ok := parseDurationSegment(timePart, true)
		if !ok {
			return 0, false
		}

		total += parsed
	}

	return total, total > 0
}

func parseDurationSegment(segment string, isTime bool) (time.Duration, bool) {
	var total time.Duration

	digitsStart := 0

	for i := 0; i < len(segment); i++ {
		if segment[i] >= '0' && segment[i] <= '9' {
			continue
		}

		count, err := strconv.Atoi(segment[digitsStart:i])
		if err != nil {
			return 0, false
		}

		digitsStart = i + 1

		switch {
		case !isTime && segment[i] == 'W':
			total += time.Duration(count) * 7 * 24 * time.Hour
		case !isTime && segment[i] == 'D':
			total += time.Duration(count) * 24 * time.Hour
		case isTime && segment[i] == 'H':
			total += time.Duration(count) * time.Hour
		case isTime && segment[i] == 'M':
			total += time.Duration(count) * time.Minute
		case isTime && segment[i] == 'S':
			total += time.Duration(count) * time.Second
		default:
			return 0, false
		}
	}

	return total, digitsStart == len(segment)
}

func formatRecurrence(raw string) string {
	parts := strings.Split(strings.TrimSpace(raw), ";")
	values := make(map[string]string, len(parts))

	for _, part := range parts {
		key, val, ok := strings.Cut(part, "=")
		if ok {
			values[strings.ToUpper(strings.TrimSpace(key))] = strings.ToUpper(strings.TrimSpace(val))
		}
	}

	interval := 1
	if rawInterval := values["INTERVAL"]; rawInterval != "" {
		if parsed, err := strconv.Atoi(rawInterval); err == nil && parsed > 1 {
			interval = parsed
		}
	}

	base := frequencyLabel(values["FREQ"], interval)

	if values["FREQ"] == "WEEKLY" && values["BYDAY"] != "" {
		days := formatByDay(values["BYDAY"])
		if days != "" {
			return base + " on " + days
		}
	}

	return base
}

func frequencyLabel(freq string, interval int) string {
	pair, ok := frequencyLabels[freq]
	if !ok {
		return "Repeats"
	}

	if interval <= 1 {
		return pair[0]
	}

	return "Every " + strconv.Itoa(interval) + " " + pair[1]
}

func formatByDay(byDay string) string {
	tokens := strings.Split(byDay, ",")
	names := make([]string, 0, len(tokens))

	for _, token := range tokens {
		trimmed := strings.TrimSpace(token)
		if label, ok := rruleDayNames[trimmed]; ok {
			names = append(names, label)
		}
	}

	return strings.Join(names, ", ")
}

func stripMailto(value string) string {
	trimmed := strings.TrimSpace(value)
	if len(trimmed) >= 7 && strings.EqualFold(trimmed[:7], "mailto:") {
		return strings.TrimSpace(trimmed[7:])
	}

	return trimmed
}

func mapPartstat(value string) domain.AttendeeStatus {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "ACCEPTED":
		return domain.AttendeeStatusAccepted
	case "DECLINED":
		return domain.AttendeeStatusDeclined
	case "TENTATIVE":
		return domain.AttendeeStatusTentative
	default:
		return domain.AttendeeStatusNeedsAction
	}
}
