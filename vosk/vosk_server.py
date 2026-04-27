import asyncio
import json
import websockets
from vosk import Model, KaldiRecognizer

model = Model("vosk-model-ru-0.42")

async def recognize(websocket):
    rec = KaldiRecognizer(model, 16000.0)
    rec.SetWords(True)

    async for message in websocket:
        if isinstance(message, bytes):
            if rec.AcceptWaveform(message):
                await websocket.send(rec.Result())
            else:
                await websocket.send(rec.PartialResult())
        elif message == '{"eof": 1}':
            await websocket.send(rec.FinalResult())
            break

async def main():
    async with websockets.serve(recognize, "0.0.0.0", 2700):
        print("Vosk server listening on ws://0.0.0.0:2700")
        await asyncio.Future()

asyncio.run(main())