package snippet

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestClean(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		want     string
		readable bool
	}{
		{
			name:     "newsletter text part",
			text:     "View this email in your browser (https://mailchi.mp/acme/sale)\n\n** Winter sale\n------------------------------------------------------------\nShop the collection (https://shop.example.com/c?utm_source=email) before Friday.\n",
			want:     "Winter sale Shop the collection before Friday.",
			readable: true,
		},
		{
			name:     "escaped entities",
			text:     "Rubik&#x27;s Cube Impossible 3x3 Puzzle Cube &amp; Brain Teaser",
			want:     "Rubik's Cube Impossible 3x3 Puzzle Cube & Brain Teaser",
			readable: true,
		},
		{
			name:     "ampersand without entity",
			text:     "Rock &notable things & more",
			want:     "Rock &notable things & more",
			readable: true,
		},
		{
			name:     "gmail reply",
			text:     "Sounds good, see you then! On Mon, Dec 14, 2026 at 3:02 PM Jane Doe <jane@example.com> wrote: > Are we still on?",
			want:     "Sounds good, see you then!",
			readable: true,
		},
		{
			name:     "plain reply with quote lines and signature",
			text:     "Works for me.\r\n\r\n> Can we move it to 4?\r\n> Thanks\r\n\r\n-- \r\nJane Doe\r\nAcme Inc\r\n",
			want:     "Works for me.",
			readable: true,
		},
		{
			name:     "outlook reply",
			text:     "Approved. ________________________________ From: Bob Smith Sent: Monday, December 14, 2026 9:00 AM To: Jane Subject: PO 42",
			want:     "Approved.",
			readable: true,
		},
		{
			name:     "lowercase on is not a reply header",
			text:     "Thanks for the update on the 5 tickets. On Mon, Dec 14, 2026 Bob <bob@example.com> wrote: hi",
			want:     "Thanks for the update on the 5 tickets.",
			readable: true,
		},
		{
			name:     "forward without a note keeps the forwarded header",
			text:     "---------- Forwarded message --------- From: Bob <bob@example.com> Date: Mon, Dec 14, 2026 Subject: Plans",
			want:     "Forwarded message From: Bob <bob@example.com> Date: Mon, Dec 14, 2026 Subject: Plans",
			readable: true,
		},
		{
			name:     "greeting",
			text:     "Hi Tahmid, can you send the deck before Friday?",
			want:     "Can you send the deck before Friday?",
			readable: true,
		},
		{
			name:     "greeting alone",
			text:     "Hi Tahmid,",
			want:     "Hi Tahmid",
			readable: true,
		},
		{
			name:     "trouble viewing and click here",
			text:     "Having trouble viewing this email? Click here. Your December statement is ready",
			want:     "Your December statement is ready",
			readable: true,
		},
		{
			name:     "click here with a purpose stays",
			text:     "Click here to RSVP for Friday",
			want:     "Click here to RSVP for Friday",
			readable: true,
		},
		{
			name:     "leaked css",
			text:     "@media only screen and (max-width:600px){.col{width:100% !important}} Your order has shipped",
			want:     "Your order has shipped",
			readable: true,
		},
		{
			name:     "image placeholders and wrapped links",
			text:     "[image: Acme logo] Welcome to Acme. Read more <https://acme.example.com/a> or write to us [mailto:help@acme.example.com].",
			want:     "Welcome to Acme. Read more or write to us.",
			readable: true,
		},
		{
			name:     "preheader padding",
			text:     "Big news inside \u034f \u200c \u034f \u200c \u2800 \u00ad",
			want:     "Big news inside",
			readable: true,
		},
		{
			name:     "sent from device",
			text:     "On my way Sent from my iPhone",
			want:     "On my way",
			readable: true,
		},
		{
			name:     "markdown links",
			text:     "Can't see this email? [View in Your Browser](https://manage.kmail-lists.com/x) Read the [October update](https://acme.example.com/oct) now",
			want:     "Read the October update now",
			readable: true,
		},
		{
			name:     "trouble viewing without a noun",
			text:     "Product Update Having trouble viewing? October: new salary data",
			want:     "Product Update October: new salary data",
			readable: true,
		},
		{
			name:     "boilerplate cut off at the end",
			text:     "Your W-2 is ready View this email in your",
			want:     "Your W-2 is ready",
			readable: true,
		},
		{
			name:     "only boilerplate",
			text:     "View this email in your browser (https://mailchi.mp/acme/x)",
			want:     "",
			readable: false,
		},
		{
			name:     "only a link falls back to the link",
			text:     "https://youtu.be/dQw4w9WgXcQ",
			want:     "https://youtu.be/dQw4w9WgXcQ",
			readable: false,
		},
		{
			name:     "only invisible characters",
			text:     "\u200c\u00a0\u034f ",
			want:     "",
			readable: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, readable := Clean(test.text)

			if got != test.want || readable != test.readable {
				t.Fatalf("Clean(%q) = %q, %v; want %q, %v", test.text, got, readable, test.want, test.readable)
			}
		})
	}
}

func TestCleanLimitsLength(t *testing.T) {
	got, _ := Clean(strings.Repeat("word ", 100) + "https://example.com/" + strings.Repeat("x", 5000))

	if count := utf8.RuneCountInString(got); count > MaxRunes || count < MaxRunes-5 {
		t.Fatalf("got %d runes: %q", count, got)
	}
}
