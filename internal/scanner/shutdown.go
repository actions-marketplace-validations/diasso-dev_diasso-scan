package scanner

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Shutdown: models in the code that their vendor stops serving, or has stopped serving, on its own API.
type Shutdown struct {
	Models      []string `json:"models"` // as written in the code
	Date        string   `json:"date"`
	Replacement string   `json:"replacement,omitempty"` // the vendor's own pick; left out when that one is on the list too
	Source      string   `json:"source"`
	Text        string   `json:"text"`
}

type shutdownRow struct {
	date, replacement, models string
	rerouted                  bool // the vendor keeps answering, with the replacement
}

// shutdownsRead is the day every page below was read. A later date can still move, so the text never says "stopped" for one.
const shutdownsRead = "2026-12-30"

// shutdownVendors is keyed by provider id: only calls to the vendor's own API. Azure OpenAI, Bedrock, Vertex AI and
// the gateways set their own dates, so they have no entry. Ids are exactly the ones each page lists, less o1 and
// o3 (too short to tell from any other string), agents, the "-completions" and "ft-" names, and those stopped before September 2024.
// ponytail: a hand-kept table; read the four pages again before a release and move shutdownsRead.
var shutdownVendors = map[string]struct {
	company, api, source string
	rows                 []shutdownRow
}{
	"openai": {"OpenAI", "OpenAI API", "https://developers.openai.com/api/docs/deprecations", []shutdownRow{
		{"2027-06-01", "gpt-realtime-2.1", "gpt-realtime-2", false},
		{"2027-06-01", "gpt-live-1.1", "gpt-live-1", false},
		{"2027-04-01", "gpt-6.2-sol", "gpt-5.3-codex gpt-5.1 gpt-5.1-2025-11-13", false},
		{"2027-04-01", "gpt-6-luna", "gpt-5.4-nano gpt-5.4-nano-2026-03-17", false},
		{"2027-02-26", "gpt-live-transcribe or gpt-transcribe", "whisper-1 gpt-4o-transcribe gpt-4o-mini-transcribe gpt-4o-mini-transcribe-2025-12-15 gpt-4o-transcribe-diarize", false},
		{"2027-02-10", "gpt-image-2.6-sunburst or gpt-image-2.6-flare", "gpt-image-2 gpt-image-2-2026-04-21", false},
		{"2027-02-01", "", "gpt-5.5-cyber-preview", false},
		{"2027-01-20", "gpt-realtime-2.1", "gpt-4o-realtime gpt-realtime gpt-realtime-2025-08-28", false},
		{"2027-01-20", "gpt-audio-1.5", "gpt-4o-audio gpt-4o-mini-audio gpt-audio gpt-audio-2025-08-28 gpt-audio-mini gpt-audio-mini-2025-12-15", false},
		{"2027-01-20", "gpt-realtime-2.1-mini", "gpt-4o-mini-realtime gpt-realtime-mini gpt-realtime-mini-2025-12-15", false},
		{"2027-01-20", "", "gpt-4o-mini-transcribe-2025-03-20", false},
		{"2027-01-14", "gpt-6-luna", "gpt-4o gpt-4o-2024-08-06 gpt-4o-2024-11-20 gpt-4o-mini gpt-4o-mini-2024-07-18 gpt-4.1 gpt-4.1-2025-04-14 gpt-4.1-mini gpt-4.1-mini-2025-04-14", false},
		{"2027-01-06", "gpt-realtime-2.1-mini", "tts-1 tts-1-hd gpt-4o-mini-tts gpt-4o-mini-tts-2025-03-20 gpt-4o-mini-tts-2025-12-15", false},
		{"2026-12-11", "gpt-6.2-sol", "gpt-5 gpt-5-2025-08-07 o3-2025-04-16", false},
		{"2026-12-11", "gpt-6.1-terra", "gpt-5-mini gpt-5-mini-2025-08-07", false},
		{"2026-12-11", "gpt-6-luna", "gpt-5-nano gpt-5-nano-2025-08-07", false},
		{"2026-12-11", "gpt-6.2-sol (reasoning.mode: pro) in the Responses API", "gpt-5-pro gpt-5-pro-2025-10-06 o3-pro o3-pro-2025-06-10", false},
		{"2026-12-01", "gpt-image-2.6-sunburst or gpt-image-2.6-flare", "gpt-image-1-mini gpt-image-1.5 gpt-image-1.5-2025-12-16 chatgpt-image-latest", false},
		{"2026-10-23", "gpt-5.6-terra", "gpt-3.5-turbo-0125 gpt-3.5-turbo o4-mini-2025-04-16 o4-mini", false},
		{"2026-10-23", "gpt-5.6-sol", "gpt-4-0613 gpt-4 gpt-4-1106-preview gpt-4-turbo gpt-4-turbo-2024-04-09 gpt-4o-2024-05-13 o1-2024-12-17 o3-mini-2025-01-31 o3-mini", false},
		{"2026-10-23", "gpt-5.6-luna", "gpt-4.1-nano gpt-4.1-nano-2025-04-14", false},
		{"2026-10-23", "gpt-image-2.5-sunburst or gpt-image-2.5-flare", "gpt-image-1", false},
		{"2026-10-23", "gpt-5.6-sol (reasoning.mode: pro)", "o1-pro-2025-03-19 o1-pro", false},
		{"2026-10-01", "", "gpt-5.4-cyber", false},
		{"2026-09-28", "gpt-5.6-terra", "gpt-3.5-turbo-instruct gpt-3.5-turbo-1106 babbage-002 davinci-002", false},
		{"2026-09-24", "", "sora-2 sora-2-pro sora-2-2025-10-06 sora-2-2025-12-08 sora-2-pro-2025-10-06", false},
		{"2026-08-10", "gpt-5.6-sol", "gpt-5.2-chat-latest gpt-5.3-chat-latest", false},
		{"2026-07-23", "gpt-5.6-terra", "gpt-4o-mini-search-preview-2025-03-11 gpt-4o-search-preview-2025-03-11 gpt-5.1-codex-mini computer-use-preview computer-use-preview-2025-03-11", false},
		{"2026-07-23", "gpt-5.6-sol", "gpt-5-chat-latest gpt-5-codex gpt-5.1-chat-latest gpt-5.1-codex gpt-5.1-codex-max o3-deep-research-2025-06-26 o3-deep-research o4-mini-deep-research-2025-06-26 o4-mini-deep-research gpt-5.2-codex", false},
		{"2026-07-23", "gpt-audio-1.5", "gpt-audio-mini-2025-10-06", false},
		{"2026-07-23", "gpt-realtime-2.1-mini", "gpt-realtime-mini-2025-10-06", false},
		{"2026-05-12", "", "dall-e-2 dall-e-3", false},
		{"2026-05-07", "gpt-realtime-1.5", "gpt-4o-realtime-preview gpt-4o-realtime-preview-2025-06-03 gpt-4o-realtime-preview-2024-12-17", false},
		{"2026-05-07", "", "gpt-4o-mini-realtime-preview gpt-4o-mini-audio-preview", false},
		{"2026-05-07", "gpt-audio-1.5", "gpt-4o-audio-preview", false},
		{"2026-03-26", "", "gpt-4-0314 gpt-4-0125-preview gpt-4-turbo-preview", false},
		{"2026-02-17", "", "chatgpt-4o-latest", false},
		{"2026-02-12", "gpt-5-codex-mini", "codex-mini-latest", false},
		{"2025-10-27", "omni-moderation", "text-moderation-stable text-moderation-latest text-moderation-007", false},
		{"2025-10-27", "", "o1-mini", false},
		{"2025-10-10", "gpt-realtime-1.5", "gpt-4o-realtime-preview-2024-10-01", false},
		{"2025-10-10", "gpt-audio-1.5", "gpt-4o-audio-preview-2024-10-01", false},
		{"2025-07-28", "", "o1-preview", false},
		{"2025-07-14", "", "gpt-4.5-preview", false},
		{"2025-06-06", "", "gpt-4-32k gpt-4-32k-0613 gpt-4-32k-0314", false},
		{"2024-12-06", "", "gpt-4-vision-preview gpt-4-1106-vision-preview", false},
		{"2024-09-13", "", "gpt-3.5-turbo-0613 gpt-3.5-turbo-16k-0613 gpt-3.5-turbo-0301", false},
	}},
	// The page lists the dated ids. Their aliases (-latest, -4-0, claude-opus-4-1) are in Anthropic's own SDKs with the same
	// dates: DEPRECATED_MODELS in anthropic-sdk-python v0.115.0, and for claude-3-opus-latest message.go in anthropic-sdk-go
	// v1.19.0. claude-3-5-sonnet-latest has no date in either, so it is left out.
	"anthropic": {"Anthropic", "Claude API", "https://platform.claude.com/docs/en/about-claude/model-deprecations", []shutdownRow{
		{"2027-01-22", "claude-opus-5-6 or claude-opus-5-5", "claude-opus-4-5 claude-opus-4-5-20251101", false},
		{"2026-11-30", "claude-sonnet-5-6", "claude-sonnet-4-5 claude-sonnet-4-5-20250929", false},
		{"2026-08-05", "claude-opus-4-8", "claude-opus-4-1 claude-opus-4-1-20250805", false},
		{"2026-06-15", "claude-sonnet-5-5", "claude-sonnet-4-0 claude-sonnet-4-20250514", false},
		{"2026-06-15", "claude-opus-4-8", "claude-opus-4-0 claude-opus-4-20250514", false},
		{"2026-04-20", "claude-haiku-4-5-20251001", "claude-3-haiku-20240307", false},
		{"2026-02-19", "claude-haiku-4-5-20251001", "claude-3-5-haiku-latest claude-3-5-haiku-20241022", false},
		{"2026-02-19", "claude-sonnet-5-5", "claude-3-7-sonnet-latest claude-3-7-sonnet-20250219", false},
		{"2026-01-05", "claude-opus-4-8", "claude-3-opus-latest claude-3-opus-20240229", false},
		{"2025-10-28", "claude-sonnet-5-5", "claude-3-5-sonnet-20240620 claude-3-5-sonnet-20241022", false},
		{"2025-07-21", "claude-opus-4-8", "claude-2.0 claude-2.1", false},
		{"2025-07-21", "claude-sonnet-5-5", "claude-3-sonnet-20240229", false},
		{"2024-11-06", "claude-haiku-4-5-20251001", "claude-1.0 claude-1.1 claude-1.2 claude-1.3 claude-instant-1.0 claude-instant-1.1 claude-instant-1.2", false},
	}},
	// The page names replacements by product name. Mistral's GLM ids are left out: other hosts serve the same names.
	"mistral": {"Mistral", "Mistral API", "https://docs.mistral.ai/models", []shutdownRow{
		{"2027-04-30", "Mistral Large 4", "mistral-large-2512 mistral-medium-3-5 mistral-medium-latest", false},
		{"2027-04-30", "Voxtral Mini Transcribe 3", "voxtral-mini-2602 voxtral-mini-latest", false},
		{"2027-04-30", "Voxtral Mini Transcribe Realtime 3", "voxtral-mini-transcribe-realtime-2602 voxtral-mini-realtime-latest", false},
		{"2027-04-30", "Voxtral Mini TTS 3", "voxtral-mini-tts-2603", false},
		{"2026-12-31", "", "codestral-2508 codestral-latest", false},
		{"2026-09-30", "OCR 4.1", "mistral-ocr-4-0", false},
		{"2026-09-30", "", "labs-leanstral-1-5", false},
		{"2026-08-31", "", "mistral-medium-2505 mistral-medium-2508", false},
		{"2026-07-31", "", "magistral-medium-2509 magistral-medium-latest devstral-2512 devstral-latest devstral-medium-latest", false},
		{"2026-07-31", "Mistral Small 4", "mistral-small-2506 magistral-small-2509 magistral-small-latest", false},
		{"2026-07-31", "Ministral 3 (8B)", "open-mistral-nemo-2407 open-mistral-nemo", false},
		{"2026-06-30", "Mistral Moderation 2", "mistral-moderation-2411", false},
		{"2026-06-30", "", "labs-leanstral-2603", false},
		{"2026-05-31", "", "pixtral-large-2411 pixtral-large-latest mistral-large-2411 devstral-medium-2507 voxtral-mini-2507", false},
		{"2026-05-31", "OCR 4.1", "mistral-ocr-2505", false},
		{"2026-05-31", "Mistral Small 4", "devstral-small-2507", false},
		{"2026-04-30", "Ministral 3 (8B)", "labs-mistral-small-creative", false},
		{"2026-03-31", "", "labs-devstral-small-2512 devstral-small-latest", false},
		{"2025-12-31", "Ministral 3 (14B)", "pixtral-12b-2409", false},
		{"2025-12-31", "Ministral 3 (3B)", "ministral-3b-2410", false},
		{"2025-12-31", "Ministral 3 (8B)", "ministral-8b-2410", false},
		{"2025-12-31", "OCR 4.1", "mistral-ocr-2503", false},
		{"2025-11-30", "Mistral Small 4", "mistral-small-2409 mistral-small-2501 mistral-small-2503 magistral-small-2506 magistral-small-2507", false},
		{"2025-11-30", "", "codestral-2501 devstral-small-2505 magistral-medium-2506 magistral-medium-2507", false},
		{"2025-09-30", "Mistral Small 4", "mistral-saba-2502 mistral-saba-latest", false},
		{"2025-06-16", "", "codestral-2405 mistral-medium-2312 mistral-large-2402", false},
		{"2025-06-16", "Mistral Small 4", "mistral-small-2402", false},
		{"2025-06-06", "", "open-codestral-mamba", false},
		{"2025-03-30", "Mistral Small 4", "open-mixtral-8x7b open-mixtral-8x22b", false},
		{"2025-03-30", "Ministral 3 (8B)", "open-mistral-7b", false},
		{"2025-03-30", "", "mistral-large-2407", false},
	}},
	"google-gemini": {"Google", "Gemini API", "https://ai.google.dev/gemini-api/docs/deprecations", []shutdownRow{
		{"2028-05-14", "gemini-embedding-2", "gemini-embedding-001", false},
		{"2027-05-07", "gemini-3.5-flash-lite", "gemini-3.1-flash-lite", false},
		{"2027-03-31", "gemini-live-1", "gemini-2.5-flash-native-audio-preview-12-2025", false},
		{"2027-03-15", "gemini-3.1-flash-lite-image", "gemini-2.5-flash-image", false},
		{"2027-01-30", "gemini-3.8-flash-tts or gemini-3.8-flash-lite-tts", "gemini-3.1-flash-tts-preview gemini-2.5-flash-preview-tts gemini-2.5-pro-preview-tts", false},
		{"2026-12-15", "gemini-4-carbon", "gemini-4-argon", true},
		{"2026-12-15", "", "lyria-realtime-exp", false},
		{"2026-12-10", "gemini-omni-1.2-flash", "gemini-omni-1.1-flash", true},
		{"2026-12-01", "gemini-3.8-flash", "gemini-2.5-pro", true},
		{"2026-12-01", "gemini-3.5-flash-lite", "gemini-2.5-flash", true},
		{"2026-11-06", "gemini-embedding-2", "gemini-embedding-2-preview", true},
		{"2026-10-22", "gemini-omni-1.2-flash", "gemini-omni-flash-preview veo-3.1-lite-generate-preview veo-3.1-generate-preview veo-3.1-fast-generate-preview", false},
		{"2026-08-31", "gemini-robotics-er-2-preview", "gemini-robotics-er-1.6-preview", false},
		{"2026-08-17", "gemini-nano-banana-3", "imagen-4.0-generate-001 imagen-4.0-ultra-generate-001 imagen-4.0-fast-generate-001", false},
		{"2026-07-28", "gemini-3.8-flash", "gemini-2.5-computer-use-preview-10-2025", false},
		{"2026-06-30", "gemini-omni-1.2-flash", "veo-3.0-generate-001 veo-3.0-fast-generate-001 veo-2.0-generate-001", false},
		{"2026-06-25", "gemini-nano-banana-3", "gemini-3.1-flash-image-preview", false},
		{"2026-06-25", "gemini-3-pro-image", "gemini-3-pro-image-preview", false},
		{"2026-06-01", "gemini-3.6-flash", "gemini-2.0-flash gemini-2.0-flash-001", false},
		{"2026-06-01", "", "gemini-2.0-flash-lite gemini-2.0-flash-lite-001", false},
		{"2026-05-25", "", "gemini-3.1-flash-lite-preview", false},
		{"2026-04-30", "gemini-robotics-er-2-preview", "gemini-robotics-er-1.5-preview", false},
		{"2026-03-31", "", "gemini-2.5-flash-lite-preview-09-2025", false},
		{"2026-03-09", "gemini-3.1-pro-preview", "gemini-3-pro-preview", false},
		{"2026-02-17", "gemini-3.5-flash-lite", "gemini-2.5-flash-preview-09-2025", false},
		{"2026-02-17", "gemini-nano-banana-3", "imagen-4.0-generate-preview-06-06 imagen-4.0-ultra-generate-preview-06-06", false},
		{"2026-01-15", "gemini-nano-banana-3", "gemini-2.5-flash-image-preview", false},
		{"2026-01-14", "gemini-embedding-2", "text-embedding-004", false},
		{"2025-12-09", "", "gemini-2.0-flash-lite-preview gemini-2.0-flash-lite-preview-02-05", false},
		{"2025-12-09", "gemini-4-live", "gemini-2.0-flash-live-001 gemini-live-2.5-flash-preview", false},
		{"2025-12-02", "gemini-3.8-flash", "gemini-2.5-pro-preview-03-25 gemini-2.5-pro-preview-05-06 gemini-2.5-pro-preview-06-05", false},
		{"2025-11-18", "gemini-3.6-flash", "gemini-2.5-flash-preview-05-20", false},
		{"2025-11-14", "gemini-nano-banana-3", "gemini-2.0-flash-preview-image-generation", false},
		{"2025-11-12", "gemini-omni-1.2-flash", "veo-3.0-generate-preview veo-3.0-fast-generate-preview", false},
		{"2025-11-10", "gemini-nano-banana-3", "imagen-3.0-generate-002", false},
		{"2025-10-30", "gemini-embedding-2", "gemini-embedding-exp gemini-embedding-exp-03-07 embedding-001 embedding-gecko-001", false},
		{"2025-09-29", "", "gemini-1.5-pro gemini-1.5-flash gemini-1.5-flash-8b", false}, // on geminiChangelog; it does not name the -latest, -001 and -002 ids
	}},
}

// geminiChangelog dates the Gemini 1.5 models (entry of 2025-09-29), which the deprecations page no longer lists.
const geminiChangelog = "https://ai.google.dev/gemini-api/docs/changelog"

// stoppingModels: every id in the table -> its model family, so the scanner reads the ones the patterns in families do not know.
var stoppingModels = func() map[string]string {
	m := map[string]string{}
	for _, fm := range families {
		for _, r := range shutdownVendors[fm.def].rows {
			for _, id := range strings.Fields(r.models) {
				m[id] = fm.name
			}
		}
	}
	return m
}()

// now is the clock for dates in reports. SOURCE_DATE_EPOCH pins it for reproducible output; tests replace it.
var now = func() time.Time {
	if s, err := strconv.ParseInt(os.Getenv("SOURCE_DATE_EPOCH"), 10, 64); err == nil {
		return time.Unix(s, 0)
	}
	return time.Now()
}

// shutdowns lists what the vendor's page says about these model ids, one entry per row of the table.
func shutdowns(provider string, models []string) []Shutdown {
	v := shutdownVendors[provider]
	var out []Shutdown
	for _, r := range v.rows {
		s := Shutdown{Date: r.date, Replacement: r.replacement, Source: v.source}
		for _, m := range models {
			if contains(strings.Fields(r.models), m[strings.LastIndexAny(m, "/:")+1:]) { // "openai/gpt-4o", "models/gemini-2.5-pro"
				s.Models = append(s.Models, m)
			}
		}
		if s.Models == nil {
			continue
		}
		if strings.HasPrefix(r.models, "gemini-1.5-") {
			s.Source = geminiChangelog
		}
		what, passed, early := strings.Join(s.Models, ", ")+" on the "+v.api, now().UTC().Format(time.DateOnly) > r.date, provider == "google-gemini"
		switch {
		case r.rerouted:
			s.Text = fmt.Sprintf("From %s, %s answers calls to %s with %s.", r.date, v.company, what, r.replacement)
		case r.date <= shutdownsRead && passed:
			s.Text = fmt.Sprintf("%s stopped serving %s on %s.", v.company, what, r.date)
		case early && passed: // Google: "the earliest possible dates on which a model might be retired"
			s.Text = fmt.Sprintf("The earliest date %s gave for stopping %s, %s, has passed.", v.company, what, r.date)
		case early:
			s.Text = fmt.Sprintf("%s may stop serving %s from %s, the earliest date it gives.", v.company, what, r.date)
		case passed:
			s.Text = fmt.Sprintf("%s said it would stop serving %s on %s, and that date has passed.", v.company, what, r.date)
		default:
			s.Text = fmt.Sprintf("%s stops serving %s on %s.", v.company, what, r.date)
		}
		if r.replacement != "" && !r.rerouted {
			s.Text += fmt.Sprintf(" %s names %s as the replacement.", v.company, r.replacement)
			if provider == "mistral" { // its lifecycle page: a call to a retired model fails, or the replacement answers it
				s.Text += " Old calls may go to that one."
			}
		}
		s.Text += fmt.Sprintf(" Source: %s (read %s).", s.Source, shutdownsRead)
		out = append(out, s)
	}
	return out
}

func shutdownText(ss []Shutdown) string {
	var out []string
	for _, s := range ss {
		out = append(out, s.Text)
	}
	return strings.Join(out, " ")
}
