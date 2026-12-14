package main

import (
	"fmt"
	"strings"
)

// buildLanguage is the fallback language baked into the binary at build
// time (-X main.buildLanguage=ru|en, see Makefile). It only matters for
// global strings (the /compression-stats command name) and users whose
// Mattermost locale is neither en nor ru.
var buildLanguage = "ru"

type messages struct {
	language           string
	commandDisplayName string
	statsSummaryFormat string
}

func currentMessages() messages {
	return messagesFor(buildLanguage)
}

// messagesForUserLocale maps a Mattermost user locale to a supported
// language; unsupported locales fall back to the build language.
func messagesForUserLocale(locale string) messages {
	switch {
	case strings.HasPrefix(strings.ToLower(locale), "en"):
		return messagesFor("en")
	case strings.HasPrefix(strings.ToLower(locale), "ru"):
		return messagesFor("ru")
	default:
		return currentMessages()
	}
}

// messagesForUser resolves localized texts by the user's Mattermost
// locale, falling back to the build language when the user cannot be
// loaded.
func (p *Plugin) messagesForUser(userID string) messages {
	if p.API == nil || userID == "" {
		return currentMessages()
	}
	user, appErr := p.API.GetUser(userID)
	if appErr != nil || user == nil {
		return currentMessages()
	}
	return messagesForUserLocale(user.Locale)
}

func messagesFor(language string) messages {
	if language == "en" {
		return messages{
			language:           "en",
			commandDisplayName: "Compression stats",
			statsSummaryFormat: "Compression stats: %d files compressed, %d bytes saved.",
		}
	}

	return messages{
		language:           "ru",
		commandDisplayName: "Статистика сжатия",
		statsSummaryFormat: "Статистика сжатия: сжато %d, сэкономлено %d байт.",
	}
}

func (m messages) statsSummary(compressed, savedBytes int64) string {
	return fmt.Sprintf(m.statsSummaryFormat, compressed, savedBytes)
}
