# super special in depth guide

## just kidding

## dependencies

### Windows (WSL)

```bash
source ./venv/bin/activate
pip install -r requirements.txt
```

### No Nvidia GPU

```bash
source ./venv/bin/activate
pip install onnxruntime
pip install piper-tts fastapi uvicorn
```

and also comment out `use_cuda=True`
