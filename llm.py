import sys
import os
import requests

# ----------------------------
# Configuration
# ----------------------------
OPENROUTER_API_KEY = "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"
OPENROUTER_URL = "https://openrouter.ai/api/v1/chat/completions"

MODEL = "mistralai/mistral-7b-instruct"  # cheap + good
OUTPUT_FILE = "generated.sh"


def read_input() -> str:
    if len(sys.argv) > 1:
        return " ".join(sys.argv[1:])
    return input("What do you want to run? ").strip()


def build_messages(user_intent: str) -> list:
    system_prompt = """
You are a security-conscious Unix shell assistant.

Your task:
- Convert the user's request into a SAFE bash script.
- Output ONLY a valid bash script.

Rules:
- NEVER use rm, mv on system paths, dd, shutdown, reboot, or destructive commands.
- NEVER delete files.
- NEVER modify system directories (/etc, /usr, /bin, /System).
- If the request is unsafe or ambiguous:
  - Output a bash script that ONLY echoes:
    "This command is unsafe and cannot be run."

Output format:
- Output ONLY the bash script.
- Start with #!/bin/bash
- No markdown
- No explanations
- Remove any markdown in the existing output
"""

    return [
        {"role": "system", "content": system_prompt.strip()},
        {"role": "user", "content": user_intent},
    ]


def call_llm(messages: list) -> str:
    headers = {
        "Authorization": f"Bearer {OPENROUTER_API_KEY}",
        "Content-Type": "application/json",
        # Optional but recommended
        "HTTP-Referer": "http://localhost",
        "X-Title": "AI Unix Shell",
    }

    payload = {
        "model": MODEL,
        "messages": messages,
        "temperature": 0.0,
    }

    response = requests.post(OPENROUTER_URL, headers=headers, json=payload)
    response.raise_for_status()

    data = response.json()
    return data["choices"][0]["message"]["content"].strip()


def write_script(script: str):
    script=script.replace("```bash", "")
    script=script.replace("```", "")
    
    with open(OUTPUT_FILE, "w") as f:
        f.write(script + "\n")

    os.chmod(OUTPUT_FILE, 0o755)


def main():
    if not OPENROUTER_API_KEY:
        print("ERROR: OPENROUTER_API_KEY not set")
        return

    user_intent = read_input()
    if not user_intent:
        print("No input provided.")
        return

    messages = build_messages(user_intent)
    script = call_llm(messages)

    write_script(script)
    print(f"Safe bash script written to ./{OUTPUT_FILE}")


if __name__ == "__main__":
    main()
