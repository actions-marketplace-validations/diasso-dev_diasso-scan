package scanner

import "testing"

// Plain HTTP calls in C#, PHP and Rust, one per client library.
func TestHTTPClients(t *testing.T) {
	const u, b = "\"https://api.openai.com/v1/chat/completions\"", "\"https://api.openai.com/v1/\""
	cs := func(s string) map[string]string { return one("A.cs", "class A {\n  "+s+"\n}\n") }
	php := func(s string) map[string]string { return one("a.php", "<?php\nfunction f($b) {\n  "+s+"\n}\n") }
	checkCalled(t, []calledCase{
		{"PostAsync", cs("async Task F() { await client.PostAsync(" + u + ", c); }"), "openai"},
		{"PostAsync on lines", cs("async Task F() {\n    var r = await _http.PostAsync(\n        " + u + ",\n        c);\n  }"), "openai"},
		{"PostAsJsonAsync", cs("async Task F() { await _httpClient.PostAsJsonAsync(" + u + ", c); }"), "openai"},
		{"PostAsync new Uri", cs("async Task F() { await client.PostAsync(new Uri(" + u + "), c); }"), "openai"},
		{"GetStringAsync", cs("async Task F() { await client.GetStringAsync(\"https://api.openai.com/v1/models\"); }"), "openai"},
		{"BaseAddress", cs("void F() { client.BaseAddress = new Uri(" + b + "); }"), "openai"},
		{"BaseAddress in a new client", cs("HttpClient c = new HttpClient { BaseAddress = new Uri(" + b + ") };"), "openai"},
		{"AddHttpClient", cs("void F() { services.AddHttpClient(\"ai\", c => { c.BaseAddress = new Uri(" + b + "); }); }"), "openai"},
		{"WebRequest", cs("void F() { var r = WebRequest.Create(" + u + "); }"), "openai"},
		{"Flurl", cs("async Task F() { await " + u + ".WithOAuthBearerToken(k).PostJsonAsync(b); }"), "openai"},
		{"Guzzle", php("$client->post(" + u + ", $b);"), "openai"},
		{"Guzzle on lines", php("$r = $client->post(\n    " + u + ",\n    $b\n  );"), "openai"},
		{"file_get_contents", php("file_get_contents(" + u + ", false, $ctx);"), "openai"},
		{"Rust constant", one("src/a.rs", "const API: &str = "+u+";\nasync fn f() { client.post(API).send().await; }\n"), "openai"},

		{"C# address only", cs("Uri Home = new Uri(" + b + ");"), ""},
		{"C# cache", cs("async Task F() { await cache.GetAsync(" + u + "); }"), ""},
		{"C# dialog", cs("void F() { Open(new Uri(" + b + ")); }"), ""},
		{"C# text method", cs("string F() { return " + u + ".Replace(\"a\", \"b\"); }"), ""},
		{"PHP collection", php("$links->put(" + u + ", $b);"), ""},
	})
}
