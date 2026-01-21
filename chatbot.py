import asyncio
import json
import os
import websockets
import requests

# ========= CONFIG =========

OPENROUTER_API_KEY = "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"
OPENROUTER_URL = "https://openrouter.ai/api/v1/chat/completions"
MODEL = "mistralai/mistral-7b-instruct"  # cheap + good

HOST = "localhost"
PORT = 8765

# ========= LLM CALL =========

def call_llm(messages):
    headers = {
        "Authorization": f"Bearer {OPENROUTER_API_KEY}",
        "Content-Type": "application/json",
    }

    payload = {
        "model": MODEL,
        "messages": messages,
    }

    resp = requests.post(OPENROUTER_URL, headers=headers, json=payload, timeout=60)
    resp.raise_for_status()

    data = resp.json()
    return data["choices"][0]["message"]["content"]


# ========= WEBSOCKET HANDLER =========

async def handle_client(websocket):
    """
    Each websocket connection gets its own conversation history.
    """
    messages = [
        {
            "role": "system",
            "content": (
                "You are a helpful terminal chatbot. "
                "Be concise, clear, and technical when needed."
            ),
        }
    ]

    try:
        async for raw in websocket:
            try:
                user_msg = raw.strip()
                if not user_msg:
                    continue
                print(f"Received message: {user_msg}")
                messages.append({"role": "user", "content": user_msg})

                reply = call_llm(messages)
                print(f"Sending reply: {reply}")
                messages.append({"role": "assistant", "content": reply})

                await websocket.send(reply)

            except websockets.exceptions.ConnectionClosed:
                # Client disconnected mid-request; treat as a normal shutdown.
                return
            except Exception as e:
                # Don't attempt to send if the connection is already closed.
                if websocket.closed:
                    return
                await websocket.send(f"Error: {str(e)}")
    except websockets.exceptions.ConnectionClosed:
        # Clean disconnect (or abrupt network drop without close frame).
        return


# ========= SERVER =========

async def main():
    if not OPENROUTER_API_KEY:
        raise RuntimeError("OPENROUTER_API_KEY not set")

    print(f"Chatbot server running on ws://{HOST}:{PORT}")

    async with websockets.serve(handle_client, HOST, PORT):
        await asyncio.Future()  # run forever


if __name__ == "__main__":
    asyncio.run(main())
