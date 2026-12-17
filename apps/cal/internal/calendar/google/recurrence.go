package google

import (
	"strconv"
	"strings"
	"time"
)

const rrulePrefix = "RRULE:"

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

var untilLayouts = []string{"20060102T150405Z", "20060102T150405", "20060102"}

func RecurrenceText(rule string) string {
	for line := range strings.SplitSeq(rule, "\n") {
		trimmed := strings.TrimSpace(line)

		if len(trimmed) >= len(rrulePrefix) && strings.EqualFold(trimmed[:len(rrulePrefix)], rrulePrefix) {
			return formatRecurrence(trimmed[len(rrulePrefix):])
		}

		if trimmed != "" && !strings.Contains(trimmed, ":") {
			return formatRecurrence(trimmed)
		}
	}

	return ""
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

	text := frequencyLabel(values["FREQ"], interval)

	if values["FREQ"] == "WEEKLY" && values["BYDAY"] != "" {
		if days := formatByDay(values["BYDAY"]); days != "" {
			text += " on " + days
		}
	}

	return text + formatEnd(values["COUNT"], values["UNTIL"])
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

func formatEnd(count, until string) string {
	if parsed, err := strconv.Atoi(count); err == nil && parsed > 0 {
		if parsed == 1 {
			return ", once"
		}

		return ", " + strconv.Itoa(parsed) + " times"
	}

	for _, layout := range untilLayouts {
		if parsed, err := time.Parse(layout, until); err == nil {
			return ", until " + parsed.Format("Jan 2, 2006")
		}
	}

	return ""
}
