package scanner

import "testing"

func TestManus(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"python", map[string]string{
			"task.py": `import os
import requests

response = requests.post(
    "https://api.manus.ai/v2/task.create",
    headers={
        "Content-Type": "application/json",
        "x-manus-api-key": os.environ["MANUS_API_KEY"],
    },
    json={
        "message": {
            "content": "hello"
        }
    },
)
print(response.json())
`,
		}, TierCalled},
		{"node", map[string]string{
			"task.ts": `const response = await fetch("https://api.manus.ai/v2/task.create", {
  method: "POST",
  headers: {
    "Content-Type": "application/json",
    "x-manus-api-key": process.env.MANUS_API_KEY!,
  },
  body: JSON.stringify({
    message: {
      content: "hello",
    },
  }),
});

const data = await response.json();
console.log(data);
`,
		}, TierCalled},
		{"older API through the OpenAI SDK", map[string]string{
			"requirements.txt": "openai\n",
			"a.py": `import os
from openai import OpenAI

client = OpenAI(
    base_url="https://api.manus.im",
    api_key=os.environ["MANUS_API_KEY"],
    default_headers={"API_KEY": os.environ["MANUS_API_KEY"]},
)
`,
		}, TierCalled},
		{"website link", map[string]string{
			"a.py": `HOMEPAGE = "https://manus.im/"
`,
		}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inv, _ := scanTree(t, tc.files)
			wantTiers(t, inv, map[string]string{"manus": tc.want})
		})
	}
}
