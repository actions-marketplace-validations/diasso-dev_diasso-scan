package scanner

import (
	"sort"
	"strings"
	"testing"
)

// found: "vendor: models" for each vendor called in the one file of a tree.
func found(t *testing.T, rel, src string) string {
	t.Helper()
	inv, _ := scanTree(t, map[string]string{rel: src})
	var out []string
	for _, p := range inv.Providers {
		if p.Subprocessor || p.Tier == TierUnlisted {
			out = append(out, strings.TrimSpace(p.ID+": "+strings.Join(p.Models, " ")))
		}
	}
	sort.Strings(out)
	return strings.Join(out, "; ")
}

// The model constants of the two Go OpenAI SDKs name the model.
func TestGoModelConstants(t *testing.T) {
	src := func(imp, body string) string {
		return "package ai\n\nimport (\n\t" + imp + "\n)\n\nfunc f() {\n" + body + "\n}\n"
	}
	const community, official = `"github.com/sashabaranov/go-openai"`, `"github.com/openai/openai-go/v3"`
	const client = "\tc := openai.NewClient(key)\n"
	for _, c := range []struct{ name, src, want string }{
		{"go-openai", src(community, client+"\tc.CreateChatCompletion(ctx, openai.ChatCompletionRequest{Model: openai.GPT4oMini})"), "openai: gpt-4o-mini"},
		{"go-openai, other names", src(community, client+"\tr := openai.CreateSpeechRequest{Model: openai.TTSModel1, Voice: openai.VoiceAlloy}\n\tm := openai.GPT4Turbo0125\n\tw := openai.Whisper1"), "openai: gpt-4-0125-preview tts-1 whisper-1"},
		{"alias", src("goopenai "+community, "\tc := goopenai.NewClient(key)\n\tm := goopenai.GPT4Dot1"), "openai: gpt-4.1"},
		{"openai-go", src(official, "\tc := openai.NewClient()\n\tp := openai.ChatCompletionNewParams{Model: openai.ChatModelGPT4_1Mini2025_04_14}\n\ts := openai.SpeechModelGPT4oMiniTTS\n\tr := openai.ResponsesModelO1Pro"), "openai: gpt-4.1-mini-2025-04-14 gpt-4o-mini-tts o1-pro"},
		{"openai-go shared", src(official+"\n\t\"github.com/openai/openai-go/v3/shared\"", "\tc := openai.NewClient()\n\tm := shared.ChatModelGPT4o"), "openai: gpt-4o"},
		{"azure", src(community, "\tc := openai.NewClientWithConfig(openai.DefaultAzureConfig(key, url))\n\tm := openai.GPT4o"), "azure-openai: gpt-4o"},
		{"not a model", src(community, client+"\tm := openai.ChatMessageRoleUser\n\tn := openai.GPT9Ultra\n\to := openai.GPT4TurboPreview"), "openai:"},
		{"table and switch", src(community, client+"\tsize := map[string]int{\n\t\topenai.GPT4: 8192,\n\t}\n\tswitch m {\n\tcase openai.GPT4o, openai.GPT4oMini:\n\t}\n\tif m == string(openai.GPT4) {\n\t}"), "openai:"},
		{"in a string", src(community, client+"\tlog.Print(\"use openai.GPT4o here\")"), "openai:"},
		{"another package", src(community+"\n\t\"example.com/app/models\"", client+"\tm := models.GPT4o"), "openai:"},
	} {
		if got := found(t, "pkg/ai/x.go", c.src); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// LiveKit Agents' OpenAI plugin sends to OpenAI, or to the company its with_x() names.
func TestLiveKitOpenAI(t *testing.T) {
	const imp = "from livekit.plugins import deepgram, openai\n"
	for _, c := range []struct{ name, src, want string }{
		{"no model", imp + "tts = openai.TTS()\n", "openai:"},
		{"model", imp + "s = AgentSession(\n    stt=openai.STT(model=\"whisper-1\"),\n    llm=openai.LLM(model=\"gpt-4o\"),\n    tts=openai.TTS(voice=\"ash\", model=\"tts-1\"),\n)\n", "openai: gpt-4o tts-1 whisper-1"},
		{"import over lines", "from livekit.plugins import (\n    silero,\n    openai as lk,\n)\nllm = lk.realtime.RealtimeModel(voice=\"ash\")\n", "openai:"},
		{"class import", "from livekit.plugins.openai import TTS\nt = TTS(model=\"tts-1-hd\")\n", "openai: tts-1-hd"},
		{"azure", imp + "llm = openai.LLM.with_azure(model=\"gpt-4o\", azure_endpoint=e)\n", "azure-openai: gpt-4o"},
		{"groq", imp + "llm = openai.LLM.with_groq(model=\"llama-3.1-8b-instant\")\n", "groq: llama-3.1-8b-instant"},
		{"base url", imp + "llm = openai.LLM(model=\"x\", base_url=\"https://api.groq.com/openai/v1\")\n", "groq:"},
		{"client handed in", "import openai as oai\nfrom livekit.plugins import openai\nc = oai.AsyncAzureOpenAI(azure_endpoint=e)\nllm = openai.LLM(client=c, model=\"gpt-4o\")\n", "azure-openai: gpt-4o"},
		{"options only", imp + "o = openai.realtime.ServerVadOptions(threshold=0.5)\n", ""},
		{"another plugin", "from livekit.plugins import silero\nv = silero.VAD.load()\n", ""},
		{"own module", "from app.plugins import openai\nt = openai.TTS()\n", ""},
	} {
		if got := found(t, "app/agent.py", c.src); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
