package scanner

import "testing"

func TestDeepL(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"python", map[string]string{
			"requirements.txt": "deepl\n",
			"translate.py": `import os

import deepl

deepl_client = deepl.DeepLClient(os.environ["DEEPL_AUTH_KEY"])

result = deepl_client.translate_text("Hello, world!", target_lang="FR")
print(result.text)
`,
		}, TierCalled},
		{"node", map[string]string{
			"package.json": `{"dependencies":{"deepl-node":"^2.2.0"}}`,
			"translate.js": `import * as deepl from 'deepl-node';

const deeplClient = new deepl.DeepLClient(process.env.DEEPL_AUTH_KEY);
const result = await deeplClient.translateText('Hello, world!', null, 'fr');
console.log(result.text);
`,
		}, TierCalled},
		{"free API host", map[string]string{
			"a.py": `import os, requests
r = requests.post("https://api-free.deepl.com/v2/translate", headers={"Authorization": "DeepL-Auth-Key " + os.environ["K"]}, json={"text": ["hi"], "target_lang": "DE"})
`,
		}, TierCalled},
		{"link to the website", map[string]string{
			"a.py": `DOCS = "https://www.deepl.com/docs-api"`,
		}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inv, _ := scanTree(t, tc.files)
			wantTiers(t, inv, map[string]string{"deepl": tc.want})
		})
	}
}
