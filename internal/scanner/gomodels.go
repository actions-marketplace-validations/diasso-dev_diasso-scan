package scanner

import (
	"regexp"
	"strings"
)

// A Go app names its OpenAI model with a constant of the SDK: openai.GPT4o in
// sashabaranov/go-openai, openai.ChatModelGPT4o in openai/openai-go.

var (
	goConstRe      = regexp.MustCompile(`\b(\w+)\.([A-Z]\w+)`)
	goCompareRe    = regexp.MustCompile(`[!=]=\s*(?:string\()?$`)
	goSharedRe     = regexp.MustCompile(`"github\.com/openai/openai-go(?:/v\d+)?/shared"`)
	goModelNameRe  = regexp.MustCompile(`^(?:(?:Chat|Audio|Speech|Image|Embedding|Moderation|Responses)Model|AllModels|CreateImageModel)?([A-Z]\w*)$`)
	goModelSquash  = strings.NewReplacer("Dot", "", "_", "")
	modelIDSquash  = strings.NewReplacer("-", "", ".", "")
	goOpenAIModels = func() map[string]string { // gpt4o -> gpt-4o
		m := map[string]string{}
		for _, ids := range []map[string]string{catalogModels, stoppingModels} {
			for id, fam := range ids {
				if fam == "openai" {
					m[modelIDSquash.Replace(id)] = id
				}
			}
		}
		return m
	}()
	// goOddModels: the go-openai constants whose name does not spell the id (completion.go, audio.go, speech.go,
	// embeddings.go and moderation.go, v1.17.0 to master, read 2026-12-30). GPT4TurboPreview was two models, so it is none.
	goOddModels = map[string]string{
		"GPT4oLatest": "chatgpt-4o-latest", "GPT4Turbo0125": "gpt-4-0125-preview", "GPT4Turbo1106": "gpt-4-1106-preview", "GPT4TurboPreview": "",
		"TTSModel1": "tts-1", "TTSModel1HD": "tts-1-hd", "TTSModelGPT4oMini": "gpt-4o-mini-tts",
		"AdaEmbeddingV2": "text-embedding-ada-002", "SmallEmbedding3": "text-embedding-3-small", "LargeEmbedding3": "text-embedding-3-large",
		"ModerationTextStable": "text-moderation-stable", "ModerationTextLatest": "text-moderation-latest",
	}
)

// goModel: the model id a constant of a Go OpenAI SDK stands for, or "". Every
// other constant spells its id: GPT4Dot1Mini, ChatModelGPT4_1Mini2025_04_14.
// ponytail: only ids in the catalog or the shutdown table are known; another
// constant gives the vendor without a model, as before.
func goModel(name string) string {
	if id, ok := goOddModels[name]; ok {
		return id
	}
	m := goModelNameRe.FindStringSubmatch(name)
	if m == nil {
		return ""
	}
	return goOpenAIModels[strings.ToLower(goModelSquash.Replace(m[1]))]
}

// goModels: the model constants on a Go line. A map key, a case label or a
// comparison (a table of context sizes, "if m == openai.GPT4o") does not say
// the app uses one.
func (l *lineScan) goModels() {
	if l.kind != "go" || len(l.sdk) == 0 && !l.goShared() || strings.HasPrefix(strings.TrimSpace(l.line), "case ") {
		return
	}
	for _, m := range goConstRe.FindAllStringSubmatchIndex(l.line, -1) {
		pkg, id := l.line[m[2]:m[3]], goModel(l.line[m[4]:m[5]])
		if id == "" || l.sdk[pkg] != "openai" && !(pkg == "shared" && l.goShared()) ||
			strings.HasPrefix(strings.TrimSpace(l.line[m[1]:]), ":") || goCompareRe.MatchString(l.line[:m[0]]) || inText(l.line[:m[0]]) {
			continue
		}
		f := l.f("model", "", id)
		f.Model, f.family = id, "openai"
		l.add(f)
	}
}
