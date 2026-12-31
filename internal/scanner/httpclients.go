package scanner

import (
	"regexp"
	"strings"
)

// HTTP requests in Java and Kotlin: java.net.http, java.net.URL, Spring's
// WebClient / RestClient / RestTemplate, Apache HttpClient, Retrofit, Unirest,
// Hutool, Fuel, Ktor and http4k. The names decide, not the file type.
var (
	// jvmFnRe: a call or constructor whose first argument is the address.
	// SetHostFrom, SetBaseUriFrom: http4k's client filters.
	jvmFnRe = regexp.MustCompile(`^(?:Set(?:Host|BaseUri)From|Http(?:Get|Post|Put|Patch)|(?:post|get)For(?:Object|Entity)|postForLocation)$`)
	// jvmURIRe: URI.create(url), Uri.of(url), new URI(url) and C#'s new Uri(url)
	// only wrap it.
	jvmURIRe = regexp.MustCompile(`\b(?:URI\.create|Uri\.of|new\s+U(?:RI|ri))\(\s*$`)
	// jvmBaseRe: the clients that take an address by .baseUrl(...) or .create(...).
	jvmBaseRe = regexp.MustCompile(`^(?:WebClient|RestClient|Retrofit)$`)
	jvmRecvRe = regexp.MustCompile(`^(?:Unirest|HttpRequest|HttpUtil|Fuel)$`)
	jvmStepRe = regexp.MustCompile(`^(?:newBuilder|get|post|put|patch|delete|method|toRequest)$`)
	jvmRestRe = regexp.MustCompile(`(?i)^\w*restTemplate$`)
	// urlOpenRe: what follows an address in new URL("...").openConnection().
	urlOpenRe = regexp.MustCompile(`^"?[^"\s()]*"?\s*\)\s*\.\s*(?:openConnection|openStream|readText)\(`)
	urlNewRe  = regexp.MustCompile(`(?:^|[^\w$.])URL\(\s*$`)
	// Ktor: client.post { url("...") }, defaultRequest { url("...") }.
	ktorURLRe   = regexp.MustCompile(`(?:^|[^\w$.])url\(\s*$`)
	ktorBlockRe = regexp.MustCompile(`(?:\.(?:get|post|put|patch|delete|request|prepare[A-Z]\w*)|(?:^|[^\w$])defaultRequest)\s*(?:\([^()]*\))?\s*$`)
)

// jvmRequest: the call name, at the end of chain, sends to its URL argument.
func jvmRequest(name string, chain []chainPart) bool {
	if jvmFnRe.MatchString(name) {
		return true
	}
	if len(chain) == 0 {
		return false
	}
	switch name {
	case "newBuilder":
		return chain[0].name == "HttpRequest"
	case "create":
		return jvmBaseRe.MatchString(chain[0].name)
	case "exchange":
		return jvmRestRe.MatchString(chain[0].name)
	case "get", "post", "put", "patch", "delete":
		return jvmRecvRe.MatchString(chain[0].name)
	case "baseUrl":
		return jvmBaseRe.MatchString(chain[len(chain)-1].name) || len(chain) > 1 && jvmBaseRe.MatchString(chain[len(chain)-2].name) // new Retrofit.Builder()
	case "uri":
		for _, c := range chain {
			if c.call && jvmStepRe.MatchString(c.name) {
				return true
			}
		}
	}
	return false
}

// jvmSent: the address at col of line i, after pre, is opened in place
// (new URL("...").openStream()) or set in the block of a Ktor request.
// ponytail: the block's opening line at most 8 lines up.
func jvmSent(lines []string, i int, line string, col int, pre string) bool {
	if urlNewRe.MatchString(pre) {
		return urlOpenRe.MatchString(line[col:])
	}
	if !ktorURLRe.MatchString(pre) {
		return false
	}
	s := logLitRe.ReplaceAllString(strings.Join(append(append([]string{}, lines[max(0, i-8):i]...), pre), "\n"), `""`)
	depth := 0
	for k := strings.LastIndex(s, "url") - 1; k >= 0; k-- {
		switch s[k] {
		case '}':
			depth++
		case '{':
			if depth--; depth < 0 {
				return ktorBlockRe.MatchString(s[:k])
			}
		}
	}
	return false
}

// HTTP requests in C#: HttpClient, WebRequest and Flurl.
var (
	csVerbRe = regexp.MustCompile(`^(?:(?:Get|Post|Put|Patch|Delete)(?:AsJson|FromJson|String|Stream|ByteArray)?|DownloadString|UploadString)(?:Task)?Async$`)
	csRecvRe = regexp.MustCompile(`(?i)^_*(?:\w*client|\w*http)$`)
	csAddrRe = regexp.MustCompile(`\bBaseAddress\s*=\s*$`)
	// flurlRe: what follows the address in "...".WithOAuthBearerToken(k).PostJsonAsync(b).
	flurlRe = regexp.MustCompile(`^"?[^"\s]*"(?:\s*\.\s*(?:With|Append|Set|Allow)\w*\((?:[^()]|\([^()]*\))*\))*\s*\.\s*(?:Get|Post|Put|Patch|Delete)\w*Async\b`)
)

// csRequest: the call name, at the end of chain, sends to its URL argument.
func csRequest(name string, chain []chainPart) bool {
	return len(chain) > 0 && (csVerbRe.MatchString(name) && csRecvRe.MatchString(chain[0].name) ||
		name == "Create" && (chain[0].name == "WebRequest" || chain[0].name == "HttpWebRequest"))
}
