package mail

import "strings"

func CleanSnippet(text string) string {
	visible := strings.Map(func(r rune) rune {
		switch r {
		case '\u200b', '\u200c', '\u200d', '\u2060', '\ufeff', '\u034f', '\u00ad', '\u180e':
			return -1
		}

		return r
	}, text)

	return strings.Join(strings.Fields(visible), " ")
}
