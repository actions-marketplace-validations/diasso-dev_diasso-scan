package scanner

import (
	"regexp"
	"strings"
)

// funcDefRe: a function definition (JS/TS function or arrow const, Python def,
// Go func). ponytail: the nearest one above a client constructor is taken as
// the function that builds it; no scope tracking.
var funcDefRe = regexp.MustCompile(`^\s*(?:export\s+)?(?:default\s+)?(?:async\s+)?function\s*\*?\s*(\w+)|^\s*(?:export\s+)?(?:const|let)\s+(\w+)\s*=\s*(?:async\s*)?(?:\([^)]*\)|\w+)\s*(?::[^=]+)?=>|^\s*(?:async\s+)?def\s+(?:self\.)?(\w+)|^func\s+(?:\([^)]*\)\s*)?(\w+)`)

var (
	factoryArgRe     = regexp.MustCompile(`[(,]\s*(create[A-Z]\w*)\s*[,)]`)
	storeSetRe       = regexp.MustCompile(`["']?\bstore["']?\s*[:=]`)
	aiSDKOpenAIDepRe = regexp.MustCompile(`"@ai-sdk/openai"\s*:\s*"[\^~>=v\s]*(\d+)`)
)

// aiSDKOpenAI: the file imports the AI SDK's OpenAI provider.
func aiSDKOpenAI(lines []string) bool {
	for _, l := range lines {
		for _, m := range jsImportRe.FindAllStringSubmatch(l, -1) {
			if npmPkg(m[1]) == "@ai-sdk/openai" {
				return true
			}
		}
	}
	return false
}

// importedFactory: the function a call's receiver was built by, when this file
// imports it from the repo's own code (const client = await clientFor(id),
// clientFor imported from "@/lib/ai/client"). resolve credits the call to the
// vendor whose client that function builds (notes-ai-demo gap 2).
func importedFactory(lines []string, pre string) string {
	m := recvChainRe.FindStringSubmatch(pre)
	if m == nil {
		return ""
	}
	root := strings.Split(m[1], ".")[0]
	q := regexp.QuoteMeta(root)
	assign := regexp.MustCompile(`(?:^|[^\w.$])` + q + `\s*(?::[^=]*)?=\s*(?:await\s+)?([A-Za-z_$][\w$]*)\s*\(`)
	for _, l := range lines {
		a := assign.FindStringSubmatch(l)
		if a == nil {
			continue
		}
		name := regexp.MustCompile(`\b` + regexp.QuoteMeta(a[1]) + `\b`)
		for _, imp := range lines {
			if (jsImportRe.MatchString(imp) || pyImportRe.MatchString(imp)) && name.MatchString(imp) {
				return a[1]
			}
		}
	}
	return ""
}

// recvChainRe: the receiver chain right before a generic call shape
// ("await self._client.agents" -> "self._client.agents").
var recvChainRe = regexp.MustCompile(`([A-Za-z_$][\w$]*(?:\.[A-Za-z_$][\w$]*)*)\s*$`)

// traces: the receivers followed in one file, by receiver and depth. A 7,000-line test file asks for the same few names thousands of times.
type traces map[traceKey]traceVal
type traceKey struct {
	chain string
	depth int
}
type traceVal struct {
	id     string
	traced bool
}

func (t traces) recv(lines []string, pre string, sdk map[string]string, depth int) (string, bool) {
	m := recvChainRe.FindStringSubmatch(pre)
	if m == nil {
		return "", false
	}
	k := traceKey{m[1], depth}
	v, ok := t[k]
	if !ok {
		v.id, v.traced = t.follow(lines, m[1], sdk, depth)
		t[k] = v
	}
	return v.id, v.traced
}

// follow takes the receiver of a generic call (messages.create, rerank)
// to what it was assigned from in the same file: "x = Ctor(", "x := pkg.New(",
// "const x = new Ctor(", "with Ctor(...) as x", or a "x: Ctor = ..."
// annotation. Any assignment naming a vendor SDK client wins. traced with id
// "" means only classes that are not a known vendor client (AIProjectClient,
// ZeroEntropy): the call is not credited to a vendor used elsewhere.
// ponytail: line regexes, no data flow; a factory function (lowercase, not a
// vendor SDK name) leaves the receiver untraced.
func (t traces) follow(lines []string, chain string, sdk map[string]string, depth int) (id string, traced bool) {
	segs := strings.Split(chain, ".")
	root := segs[0]
	if (root == "self" || root == "this" || root == "cls") && len(segs) > 1 {
		root += "." + segs[1]
	} else if v := sdk[root]; v != "" {
		return v, true // module-level call on the SDK itself (cohere.rerank, anthropic.messages)
	}
	// vendor: a name imported from a vendor SDK (Anthropic, cohere.ClientV2) or
	// a dotted path into one (google.genai.Client).
	vendor := func(ctor string) string {
		head, _, _ := strings.Cut(ctor, ".")
		if v := sdk[head]; v != "" {
			return v
		}
		if dot := strings.LastIndexByte(ctor, '.'); dot > 0 {
			if v := longestPrefix(pyIndex, ctor[:dot], '.'); v != "" && kindOf(v) != "framework" {
				return v
			}
		}
		for _, vc := range vendorCalls { // a vendor constructor from the table: InferenceClient(
			if ctor != "" && vc.re.MatchString(ctor+"(") {
				return vc.id
			}
		}
		return ""
	}
	q := regexp.QuoteMeta(root)
	assign := regexp.MustCompile(`(?:^|[^\w.$])` + q + `\s*(?::\s*([A-Za-z_$][\w$.]*)[^=]*?)?:?=\s*(?:await\s+|new\s+)?([A-Za-z_$][\w$.]*)\s*\(|\bwith\s+([A-Za-z_$][\w$.]*)\s*\(.*\bas\s+` + q + `\b`)
	for _, l := range lines {
		a := assign.FindStringSubmatch(l)
		if a == nil {
			continue
		}
		ctor := a[2] + a[3]
		if v := vendor(a[1]); v != "" {
			return v, true
		}
		if v := vendor(ctor); v != "" {
			return v, true
		}
		// index = pc.Index("docs"): follow the object it came from (two hops).
		if dot := strings.LastIndexByte(ctor, '.'); dot > 0 && depth < 2 {
			if v, ok := t.recv(lines, ctor[:dot], sdk, depth+1); ok && v != "" {
				return v, true
			}
		}
		if last := ctor[strings.LastIndexByte(ctor, '.')+1:]; last != "" && last[0] >= 'A' && last[0] <= 'Z' && !placeholderCtor[last] {
			traced = true
		}
	}
	return "", traced
}

// placeholderCtor: capitalized calls that declare a field or a type, not a
// client (pydantic PrivateAttr(), typing helpers, test mocks).
var placeholderCtor = map[string]bool{"PrivateAttr": true, "Field": true, "Optional": true, "Any": true, "TypeVar": true, "Mock": true, "MagicMock": true, "AsyncMock": true}
