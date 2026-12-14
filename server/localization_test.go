package main

import (
	"strings"
	"testing"
)

func TestMessagesForLanguage(t *testing.T) {
	en := messagesFor("en")
	if en.language != "en" {
		t.Errorf("expected en, got %q", en.language)
	}
	if en.commandDisplayName != "Compression stats" {
		t.Errorf("unexpected en display name %q", en.commandDisplayName)
	}

	ru := messagesFor("ru")
	if ru.language != "ru" {
		t.Errorf("expected ru, got %q", ru.language)
	}
	if ru.commandDisplayName == "" || ru.commandDisplayName == en.commandDisplayName {
		t.Errorf("expected distinct ru display name, got %q", ru.commandDisplayName)
	}

	// Unsupported build languages fall back to Russian, as in the
	// reactions-notifier plugin this is modeled on.
	if got := messagesFor("de"); got.language != "ru" {
		t.Errorf("expected unsupported language to fall back to ru, got %q", got.language)
	}
}

func TestMessagesForUserLocale(t *testing.T) {
	if got := messagesForUserLocale("en-US"); got.language != "en" {
		t.Errorf("expected en for en-US, got %q", got.language)
	}
	if got := messagesForUserLocale("ru-RU"); got.language != "ru" {
		t.Errorf("expected ru for ru-RU, got %q", got.language)
	}
	// Unsupported locales fall back to the build language.
	if got := messagesForUserLocale("de-DE"); got.language != currentMessages().language {
		t.Errorf("expected build language %q for de-DE, got %q", currentMessages().language, got.language)
	}
	if got := messagesForUserLocale(""); got.language != currentMessages().language {
		t.Errorf("expected build language %q for empty locale, got %q", currentMessages().language, got.language)
	}
}

func TestMessagesForUserWithoutAPI(t *testing.T) {
	p := &Plugin{}
	if got := p.messagesForUser("someuser"); got.language != currentMessages().language {
		t.Errorf("expected build language %q, got %q", currentMessages().language, got.language)
	}
	if got := p.messagesForUser(""); got.language != currentMessages().language {
		t.Errorf("expected build language %q, got %q", currentMessages().language, got.language)
	}
}

func TestStatsSummaryLocalized(t *testing.T) {
	en := messagesFor("en").statsSummary(3, 1024)
	if !strings.Contains(en, "3 files compressed") || !strings.Contains(en, "1024 bytes saved") {
		t.Errorf("unexpected en summary: %q", en)
	}

	ru := messagesFor("ru").statsSummary(3, 1024)
	if !strings.Contains(ru, "3") || !strings.Contains(ru, "1024") || strings.Contains(ru, "files compressed") {
		t.Errorf("unexpected ru summary: %q", ru)
	}
}
