package scanner

import (
	"strings"
)

// urls reads the endpoints on the line. A templated host label
// (f"https://{svc}.openai.azure.com", `https://${name}.openai.azure.com`) is
// matched as "*". A vendor host is an endpoint only where it is sent: a request
// or client argument, a base-URL setting, or a name that reaches one in this
// file. Anywhere else (a comparison, a host table) it is a "host" mention.
func (l *lineScan) urls() {
	tline, tlow := l.line, l.low
	if tmplHostRe.in(l.line, l.low) != "" {
		tline = tmplHostRe.ReplaceAllString(l.line, "x0tmpl")
		tlow = foldLine(tline)
	}
	for _, mi := range urlRe.FindAllStringSubmatchIndex(urlRe.in(tline, tlow), -1) {
		l.url(tline, mi)
	}
}

// urlRead is one URL on a line and what is known about it so far.
type urlRead struct {
	text               string // the line, templated labels replaced
	at                 []int  // urlRe's match indices in text
	pre                string // valuePrefix: the key or argument the URL is given to
	scheme, host, path string

	id, region string // the vendor, or "endpoint:host" for a host outside the table
	sure       bool   // false: a shared Azure host that may be another service
	canSend    bool   // the file and the path allow a request here
	sent       bool   // a request or client setting uses it
	addr       bool   // set under a base-URL key
	name       string // the variable it is stored in, when not sent on the spot
	site, vend bool   // the vendor's web page; found through the vendor's domain
}

// url lists one URL: whose it is, whether it is sent, then the finding.
func (l *lineScan) url(tline string, mi []int) {
	u := &urlRead{text: tline, at: mi, pre: valuePrefix(tline, mi[0]), sure: true,
		scheme: strings.ToLower(tline[mi[2]:mi[3]]), path: tline[mi[6]:mi[7]],
		host: strings.ReplaceAll(strings.ToLower(tline[mi[4]:mi[5]]), "x0tmpl", "*")}
	if !l.urlVendor(u) {
		return
	}
	l.urlSent(u)
	l.urlUnlisted(u)
	if u.id == "" || l.hosts[u.host] {
		return
	}
	l.hosts[u.host] = u.sent || !strings.HasPrefix(u.id, "endpoint:") // a pending unlisted host may still be an outbound host
	l.add(l.urlFinding(u))
	if um := urlModelRe.FindStringSubmatch(u.path); um != nil {
		if mf, ok := classifyModel(um[1]); ok && l.readsModels() {
			mf.File, mf.Line = l.rel, l.ln
			l.add(mf)
		}
	}
}

// urlVendor names the vendor of the host. It returns false for a URL that is
// no endpoint at all.
func (l *lineScan) urlVendor(u *urlRead) bool {
	u.id, u.region = matchHost(strings.ReplaceAll(u.host, "*", "x0tmpl"))
	if mcpPathRe.MatchString(u.path) {
		// An MCP server (api.githubcopilot.com/mcp/, mcp.exa.ai/mcp in an MCP
		// catalog): MCP use (appSignals), not a model or search API, and not an
		// unlisted AI endpoint (bench v0.3.0 V3, run 8 X3). ponytail: the
		// /mcp path only; an MCP server on another path stays a host.
		return false
	}
	if u.id == "" {
		u.id = pathVendor(u.host + u.path)
	}
	if azureSharedRe.MatchString(u.host) {
		if u.id, u.sure = azureShared(u.path, l.lines, l.i, l.azureOther, l.azureOpen); u.id == "" {
			return false
		}
	}
	return true
}

// urlSent works out whether a request or client setting uses the URL.
func (l *lineScan) urlSent(u *urlRead) {
	// A consumer web host (claude.ai, chatgpt.com) counts only as a request
	// URL, never through a url: key in a listing (QA T5). Nor does a
	// vendor's bare site root (url: 'https://metaso.cn/' in a mini-app
	// list, bench run 7 W4); a cluster host's root (x.cloud.qdrant.io) still does.
	// A web page on a vendor's API host (fetch("https://ollama.com/library")
	// reads the model catalog page, continue fetchModels.ts) is not its API.
	u.canSend = l.canSend && !(u.id != "" && vendorPageRe.MatchString(u.path))
	siteRoot := strings.Trim(u.path, "/") == "" && strings.TrimPrefix(u.host, "www.") == regDomain(u.host)
	u.sent = u.canSend && sentAt(l.lines, l.i, u.text, u.at[0], (u.id != "" && !siteRoot || apiURLRe.MatchString(u.host+u.path)) && !webHost(u.host))
	u.sent = u.sent || l.jsonBase && u.id != "" && baseKeyRe.MatchString(u.pre) ||
		l.camundaREST && u.id != "" && camundaValueRe.MatchString(u.pre)
	// addr: set under a base-URL key. The slot of an address parameter
	// (W1) sends the value but is not addr: a helper's endpoint
	// parameter takes any URL, weather and billing APIs too.
	u.addr = u.sent && (baseKeyRe.MatchString(ctxPrefix(l.lines, l.i, u.pre)) || endpointCtorRe.MatchString(u.pre))
	if l.code && u.canSend && urlGetterRe.MatchString(argParam(l.params, u.pre)) {
		u.sent = true
	}
	if u.canSend && !u.sent && l.code && u.id != "" && !webHost(u.host) && returnRe.MatchString(u.text[:u.at[0]]) && urlGetter(l.lines, l.i) {
		u.sent = true // AIProvider::Groq => Ok("https://api.groq.com/..."), in fn get_base_url
	}
	if u.canSend && !u.sent && l.code && u.id != "" && !webHost(u.host) && (returnedAndSent(l.lines, l.i, u.pre) || tableSent(l.lines, l.i, u.pre)) {
		u.sent = true // fetch(runtimeUrl(region)), with runtimeUrl returning this URL; fetch(HOSTS[name])
	}
	if u.canSend && !u.sent {
		u.name = assignedName(l.lines, l.i, u.text, u.at[0])
	}
	if u.id != "" && !u.sent && u.name == "" && webHost(u.host) {
		u.id = "" // a consumer web host counts only as a request URL
	}
}

// urlUnlisted: a request to a host outside the vendor table.
func (l *lineScan) urlUnlisted(u *urlRead) {
	if u.id == "" && l.code && (u.sent || u.name != "") && strings.HasPrefix(hostTarget(u.host, ""), "endpoint:") && !placeholderHost(u.host) && !nonAIHost(u.host) {
		u.id = "endpoint:" + u.host // a request to a host outside the table: kept only in AI-related files (resolve)
		// A vendor's login, console or docs host is that vendor's, as a
		// mention. ponytail: another host under its domain stays an unlisted
		// endpoint: api.inference.wandb.ai is not W&B Weave, and
		// router.tetrate.ai/auth is a signup page (50-app re-run 12-22).
		if v, ws := vendorHost(u.host); v != "" && ws {
			u.id, u.site, u.vend = v, true, true
		} else if authPathRe.MatchString(u.path) {
			u.id = "" // an OAuth / token / userinfo URL is a login, not an AI endpoint (lobe-chat's Google userinfo probe)
		}
	}
}

// urlFinding is the finding for a URL with a known vendor or an unlisted host.
func (l *lineScan) urlFinding(u *urlRead) Finding {
	e := l.f("endpoint", u.id, u.host)
	// A chat / generation-shaped path makes the request AI-related in any file.
	// So does an address setting next to an LLM client name (a provider
	// registry file that imports no AI library; bench run 7 W3), unless it
	// is an OAuth login URL (tokenEndpoint: 'https://auth.openai.com/oauth/token').
	// A base URL that names the API it speaks (openai.qiniu.com/v1,
	// api.longcat.chat/openai/v1) needs no client name near it.
	// A vendor's own other host keeps the catch-all's gate: it alone
	// never makes a file AI-related (hermes-agent's LINE adapter).
	e.aiOnly = (strings.HasPrefix(u.id, "endpoint:") || u.vend) && !aiPathRe.MatchString(u.path) &&
		!(u.addr && !authPathRe.MatchString(u.path) && (aiDialectURLRe.MatchString(u.host+u.path) || aiIdentNear(l.lines, l.i)))
	e.assign = u.name
	// Anywhere else an unlisted host is an AI endpoint only when its call
	// site carries an AI payload or path (bench bug 1): a weather,
	// Airtable or login request in an AI tool is another outbound host.
	e.aiSig = !e.aiOnly || aiHostRe.MatchString(u.host) || aiSigPathRe.MatchString(u.path) || aiCallSite(l.lines, l.i)
	if e.aiOnly && u.sent && (!e.aiSig || shareHostRe.MatchString(u.host)) && !u.vend {
		e.Kind, e.Provider = "outbound-host", ""
	}
	l.urlKind(u, &e)
	if e.Kind == "endpoint" {
		e.Region = u.region
	}
	if u.scheme == "http" || u.scheme == "ws" {
		e.Flags = []string{"plaintext-http"}
	}
	return e
}

// urlKind turns an endpoint into a "host" mention when nothing is sent to it.
func (l *lineScan) urlKind(u *urlRead, e *Finding) {
	// A constant or setting that holds the vendor's model list (Sentry's
	// OPENROUTER_MODELS_API_URL, read for prices) is a catalog read: it
	// sends the vendor no customer data (bench run 9 X14). ponytail: a
	// model list fetched in place (fetchJson(".../v1/models",
	// { Authorization: k })) still counts, as it carries the customer's
	// key; a keyed request through such a constant reads as a catalog read.
	// Gemini generates under /v1beta/models/{model}:generateContent, so
	// its /models is a generation base (gpt_academic gemini_endpoint);
	// Replicate runs models under /v1/models/{owner}/{name}/predictions.
	// A static model catalog file (models.dev/api.json, NVIDIA's
	// featured-models.json) is downloaded, never sent data (run 10 AA8).
	// A key next to the list URL (Authorization: Bearer {key} in the
	// fetch, required_env=("OPENAI_API_KEY",) in a provider registry
	// whose calls go through a library) still counts (v0.4.2 R2).
	if !u.sent && u.name == "" || modelCatalogFileRe.MatchString(u.path) || !strings.HasPrefix(u.id, "endpoint:") && u.id != "google-gemini" && u.id != "replicate" && modelListPathRe.MatchString(u.path) && assignEndRe.MatchString(u.pre) && !keyNear(l.lines, l.i) {
		e.Kind = "host"
	}
	if e.Kind == "host" && u.canSend && l.code && !webHost(u.host) && !strings.HasPrefix(u.id, "endpoint:") && !modelListPathRe.MatchString(u.path) && !modelCatalogFileRe.MatchString(u.path) {
		if fn := returnedBy(l.lines, l.i, u.pre); fn != "" {
			e.xname, e.xregion = fn+"(", u.region
		}
	}
	if u.site {
		e.Kind, e.site, e.xname = "host", true, ""
	}
	if !u.sure {
		e.Kind, e.assign, e.xname = "host", "", ""
	}
	// A stub request with a placeholder key ('Token YOUR_API_KEY', big-AGI #45) sends nothing real.
	// at indexes text, where x0tmpl can make the line longer than lines[i]
	// (PostHog: `${h}` -> x0tmpl panicked in window), so window reads text.
	if u.sent && placeholderKey(window(append([]string{u.text}, l.lines[l.i+1:]...), 0, u.at[1])) {
		e.Kind = "host"
	}
}

// stringLiterals: model ids and bare hosts in string literals (and bare config values).
func (l *lineScan) stringLiterals() {
	// Model ids in string literals (and bare config values).
	lits, litAt := literalsAt(l.line)
	if !l.code {
		if m := cfgValueRe.FindStringSubmatchIndex(l.line); m != nil {
			lits, litAt = append(lits, l.line[m[2]:m[3]]), append(litAt, m[2])
		}
	}
	for li, lit := range lits {
		// A string that is exactly a URL to a host outside the vendor table:
		// listed as an outbound host when the file is AI-related (a docs
		// search or tool endpoint an assistant calls).
		if m := urlRe.FindStringSubmatch(lit); l.code && m != nil && m[0] == lit && apiURLRe.MatchString(m[2]+m[3]) {
			h := strings.ToLower(m[2])
			_, parent, _ := strings.Cut(h, ".")
			if vendor, _ := matchHost(parent); vendor == "" && vendorDomains[regDomain(h)] == "" && !l.hosts[h] && strings.HasPrefix(hostTarget(h, ""), "endpoint:") && !nonAIHost(h) { // au.api.openai.com: a vendor's regional host
				l.hosts[h] = true
				o := l.f("outbound-host", "", h)
				o.aiOnly = true
				l.add(o)
			}
		}
		host := strings.ToLower(lit)
		if tmplHostRe.in(lit, host) != "" { // "bedrock-runtime.{region}.amazonaws.com"
			host = strings.ToLower(tmplHostRe.ReplaceAllString(lit, "x0tmpl"))
		}
		id, _ := matchHost(host)
		host = strings.ReplaceAll(host, "x0tmpl", "*")
		sure := true
		if azureSharedRe.MatchString(lit) {
			id, sure = azureShared("", l.lines, l.i, l.azureOther, l.azureOpen)
		}
		if id != "" && !l.hosts[host] {
			l.hosts[host] = true
			e := l.f("host", id, host)
			if !sure {
				// stays a mention
			} else if l.canSend && sentAt(l.lines, l.i, l.line, litAt[li], true) {
				e.Kind = "endpoint"
			} else if l.canSend {
				if e.assign = assignedName(l.lines, l.i, l.line, litAt[li]); e.assign != "" {
					e.Kind = "endpoint"
				}
			}
			if e.Kind == "endpoint" || !webHost(e.Match) {
				l.add(e)
			}
		}
		if mf, ok := classifyModel(lit); ok && l.readsModels() {
			mf.File, mf.Line = l.rel, l.ln
			// help or example text: "e.g. 'anthropic/claude-x'", placeholder="openai/gpt-4o-mini"
			mf.text = l.code && (inLiteral(l.line[:litAt[li]]) || exampleKeyRe.MatchString(valuePrefix(l.line, litAt[li])))
			mf.lcVal = codeValue(l.kind, l.line, litAt[li], lit)
			mf.liteProxy = l.proxyModel[l.i] != ""
			l.add(mf)
		}
	}
}

// baseURLSettings: a setting that points an SDK at another vendor.
func (l *lineScan) baseURLSettings() {
	if !l.code { // the vendor's id only, never the value
		if m := sdkBaseRe.FindStringSubmatch(sdkBaseRe.in(l.line, l.low)); m != nil {
			b := l.f("sdk-base", hostTarget(strings.ToLower(m[3]), m[4]), "openai") // read by resolve; never output
			if m[2] != "" {
				b.Match = "anthropic"
			}
			l.add(b)
		}
		if sw, to, ok := switchedOn(false, l.line, l.lines, l.i); ok {
			l.add(l.f("sdk-base", to, sw))
		}
		if pair := k8sEnv(l.lines, l.i); pair != "" {
			if m := sdkBaseRe.FindStringSubmatch(pair); m != nil {
				b := l.f("sdk-base", hostTarget(strings.ToLower(m[3]), m[4]), "openai")
				if m[2] != "" {
					b.Match = "anthropic"
				}
				l.add(b)
			}
			if sw, to, ok := switchedOn(false, pair, nil, 0); ok {
				l.add(l.f("sdk-base", to, sw))
			}
		}
	} else if sw, to, ok := switchedOn(true, l.line, l.lines, l.i); ok {
		b := l.f("sdk-base", to, sw)
		b.fileOnly = true
		l.add(b)
	}
}
