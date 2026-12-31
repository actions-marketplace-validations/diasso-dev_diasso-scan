package scanner

import "testing"

func TestScrapflyDetection(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"node", map[string]string{
			"package.json": `{"dependencies":{"scrapfly-sdk":"^3.0.0"}}`,
			"extract.js":   "import { ScrapflyClient, ExtractionConfig } from 'scrapfly-sdk';\nconst client = new ScrapflyClient({ key: process.env.SCRAPFLY_API_KEY });\nexport async function readSpecs(html) {\n    const result = await client.extract(new ExtractionConfig({\n        body: html,\n        content_type: 'text/html',\n        extraction_prompt: 'Extract GPU name, clock speed and VRAM as JSON',\n    }));\n    return result.data;\n}\n",
		}, TierCalled},
		{"python", map[string]string{
			"requirements.txt": "scrapfly-sdk\n",
			"app.py":           "from scrapfly import ScrapflyClient\nclient = ScrapflyClient(api_key='key')\nresult = client.scrape(config=ScrapeConfig(url='https://example.com'))\n",
		}, TierCalled},
		{"direct API", map[string]string{
			"app.ts": "export const page = fetch('https://api.scrapfly.io/scrape?key=' + key, {method: 'POST'});\n",
		}, TierCalled},
		{"dependency only", map[string]string{
			"package.json": `{"dependencies":{"scrapfly-sdk":"^3.0.0"}}`,
		}, TierMentioned},
		{"host mention", map[string]string{
			"app.ts": "const API = 'https://api.scrapfly.io/scrape';\n",
		}, TierMentioned},
		{"unrelated package", map[string]string{
			"package.json": `{"dependencies":{"scrapfly-sdk-clone":"^1.0.0"}}`,
		}, ""},
		{"bare ExtractionConfig without Scrapfly import", map[string]string{
			"app.py": "from dataclasses import dataclass\n\n@dataclass\nclass ExtractionConfig:\n    prompt: str = ''\n\ncfg = ExtractionConfig(prompt='summarize')\n",
		}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inv, _ := scanTree(t, tc.files)
			wantTiers(t, inv, map[string]string{"scrapfly": tc.want})
		})
	}
}
