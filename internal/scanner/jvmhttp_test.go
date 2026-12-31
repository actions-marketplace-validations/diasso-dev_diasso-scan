package scanner

import "testing"

// The ways Java and Kotlin code writes an HTTP request, one per client library.
func TestJVMRequests(t *testing.T) {
	const u, base = "\"https://api.openai.com/v1/chat/completions\"", "\"https://api.openai.com/v1/\""
	java := func(s string) map[string]string { return one("src/main/java/A.java", "class A {\n  "+s+"\n}\n") }
	kt := func(s string) map[string]string { return one("src/main/kotlin/a.kt", s+"\n") }
	checkCalled(t, []calledCase{
		{"HttpRequest uri", java("HttpRequest r() {\n    return HttpRequest.newBuilder()\n        .uri(URI.create(" + u + "))\n        .header(\"a\", \"b\")\n        .POST(b).build();\n  }"), "openai"},
		{"HttpRequest one line", java("HttpRequest r() { return HttpRequest.newBuilder().uri(URI.create(" + u + ")).build(); }"), "openai"},
		{"HttpRequest new URI", java("HttpRequest r() { return HttpRequest.newBuilder().uri(new URI(" + u + ")).build(); }"), "openai"},
		{"HttpRequest newBuilder", java("HttpRequest r() { return HttpRequest.newBuilder(URI.create(" + u + ")).build(); }"), "openai"},
		{"HttpRequest constant", java("static final String U = " + u + ";\n  HttpRequest r() { return HttpRequest.newBuilder(URI.create(U)).build(); }"), "openai"},
		{"URL openConnection", java("void r() {\n    URL url = new URL(" + u + ");\n    HttpURLConnection c = (HttpURLConnection) url.openConnection();\n  }"), "openai"},
		{"URL openConnection in place", java("void r() { var c = new URL(" + u + ").openConnection(); }"), "openai"},
		{"Apache HttpPost", java("void r() { HttpPost p = new HttpPost(" + u + "); client.execute(p); }"), "openai"},
		{"WebClient", java("WebClient c = WebClient.builder().baseUrl(" + base + ").build();"), "openai"},
		{"WebClient lines", java("WebClient c = WebClient.builder()\n      .defaultHeader(\"a\", key)\n      .baseUrl(" + base + ")\n      .build();"), "openai"},
		{"WebClient create", java("WebClient c = WebClient.create(" + base + ");"), "openai"},
		{"WebClient uri", java("Mono<R> r() { return webClient.post().uri(" + u + ").bodyValue(b).retrieve().bodyToMono(R.class); }"), "openai"},
		{"RestClient", java("RestClient c = RestClient.builder().baseUrl(" + base + ").build();"), "openai"},
		{"RestTemplate", java("R r() { return restTemplate.postForObject(" + u + ", e, R.class); }"), "openai"},
		{"RestTemplate constant", java("String U = " + u + ";\n  R r() { return restTemplate.postForEntity(U, e, R.class).getBody(); }"), "openai"},
		{"RestTemplate exchange", java("R r() { return restTemplate.exchange(" + u + ", HttpMethod.POST, e, R.class).getBody(); }"), "openai"},
		{"Unirest", java("void r() { Unirest.post(" + u + ").body(b).asJson(); }"), "openai"},
		{"Hutool", java("void r() { HttpRequest.post(" + u + ").body(b).execute(); }"), "openai"},
		{"Retrofit", java("Retrofit r = new Retrofit.Builder()\n      .baseUrl(" + base + ")\n      .addConverterFactory(f)\n      .build();"), "openai"},
		{"Kotlin Retrofit", kt("val r = Retrofit.Builder().baseUrl(" + base + ").build()"), "openai"},
		{"Kotlin WebClient", kt("@Bean\nfun gpt(): WebClient =\n    WebClient.builder().baseUrl(" + base + ").build()"), "openai"},
		{"Ktor url", kt("suspend fun r() = client.post {\n    url(" + u + ")\n    setBody(q)\n}"), "openai"},
		{"Ktor url one line", kt("suspend fun r() = client.post { url(" + u + ") }"), "openai"},
		{"Ktor default request", kt("val c = HttpClient(CIO) {\n    defaultRequest {\n        url(" + base + ")\n    }\n}"), "openai"},
		{"Ktor constant in a template", kt("class A {\n    companion object {\n        private const val BASE = \"https://api.openai.com/v1\"\n    }\n    suspend fun r() = client.post(\"$BASE/chat/completions\") { setBody(q) }\n}"), "openai"},
		{"Fuel", kt("val r = Fuel.post(" + u + ").body(b)"), "openai"},

		{"address only", java("URI home() { return URI.create(" + base + "); }"), ""},
		{"address printed", java("void p() { System.out.println(URI.create(" + base + ")); }"), ""},
		{"page link", java("Link l = Link.builder().baseUrl(\"https://api.openai.com/\").build();"), ""},
		{"map entry", java("Map<String, URI> m() { return Map.of(\"openai\", URI.create(" + base + ")); }"), ""},
		{"compared", java("boolean own(String h) { return h.equals(" + base + "); }"), ""},
		{"Gradle repository", kt("repositories {\n    maven {\n        url(\"https://api.openai.com/maven\")\n    }\n}"), ""},
		{"post with an image url", kt("val p = post {\n    title(\"a\")\n}\nval i = image { url(\"https://api.openai.com/a.png\") }"), ""},
	})
}
