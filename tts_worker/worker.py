from fastapi import FastAPI, HTTPException
from fastapi.responses import StreamingResponse
from pydantic import BaseModel
from piper.voice import PiperVoice
import wave
from io import BytesIO
import logging
import sys

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger("piper-worker")

model_repository: dict[str, PiperVoice] = {}

def load_model():
    """Load the Piper TTS model into memory when the server starts."""
    try:
        englishVoice = PiperVoice.load(
            model_path="./models/en_US-amy-medium.onnx",
            config_path="./models/en_US-amy-medium.onnx.json",
            use_cuda=True
        )
        model_repository["en_US"] = englishVoice
        
        germanVoice = PiperVoice.load(
            model_path="./models/de_DE-thorsten-medium.onnx",
            config_path="./models/de_DE-thorsten-medium.onnx.json",
            use_cuda=True
        )
        model_repository["de_DE"] = germanVoice
    except Exception as e:
        logger.error(f"🚨 FAILED to load models into memory: {e}")
        sys.exit(1)
        
    logger.info("✅ Loaded TTS models into memory")

app = FastAPI(on_startup=[load_model])

class TTSRequest(BaseModel):
    text: str
    language: str

@app.post("/synthesize")
def synthesize(request: TTSRequest):
    """
    Accepts text via POST request and streams back the synthesized WAV audio.
    """
    voice = model_repository.get(request.language)
    if not voice:
        logger.error("Model is not loaded. Cannot process request.")
        raise HTTPException(status_code=503, detail="TTS model is not available")

    audio_buffer = BytesIO()
    with wave.open(audio_buffer, "wb") as audio_file:
        audio_file.setframerate(voice.config.sample_rate)
        voice.synthesize_wav(request.text, audio_file)
    
    audio_buffer.seek(0)
    
    return StreamingResponse(audio_buffer, media_type="audio/wav")

