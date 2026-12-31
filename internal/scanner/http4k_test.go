package scanner

import "testing"

// http4k (Kotlin): the client's address goes through a filter, SetHostFrom or SetBaseUriFrom.
func TestHTTP4kAddress(t *testing.T) {
	const imp = "import org.http4k.client.JavaHttpClient\nimport org.http4k.core.Uri\nimport org.http4k.filter.ClientFilters\n\n"
	kt := func(s string) map[string]string { return one("src/main/kotlin/a.kt", imp+s+"\n") }
	checkCalled(t, []calledCase{
		{"host", kt("fun ai(http: HttpHandler) = object : AI {\n    private val routed = ClientFilters.SetHostFrom(Uri.of(\"https://api.anthropic.com\"))\n        .then(http)\n}"), "anthropic"},
		{"base address", kt("private val routed = SetBaseUriFrom(Uri.of(\"https://api.openai.com\")).then(http)"), "openai"},
		{"line of its own", kt("val c = ClientFilters.SetBaseUriFrom(\n    Uri.of(\"https://api.groq.com/openai/v1\")\n).then(JavaHttpClient())"), "groq"},
		{"constant", kt("val BASE = \"https://api.mistral.ai\"\nval c = SetBaseUriFrom(Uri.of(BASE)).then(JavaHttpClient())"), "mistral"},
		{"constant address", kt("val base = Uri.of(\"https://api.mistral.ai\")\nval c = SetBaseUriFrom(base).then(JavaHttpClient())"), "mistral"},
		{"request with another address", kt("fun r(a: Action) = http(\n    a.toRequest()\n        .uri(Uri.of(\"https://generativelanguage.googleapis.com/v1beta/openai/chat/completions\"))\n)"), "google-gemini"},

		{"address only", kt("val home = Uri.of(\"https://api.anthropic.com\")"), ""},
		{"link in a page", kt("val l = Link(\"API\", Uri.of(\"https://api.openai.com\"))"), ""},
		{"another of", kt("val c = SetBaseUriFrom(pick(listOf(\"https://api.openai.com\")))"), ""},
	})
}
