#!/bin/bash

set -e

DIRNAME=$(dirname "$0")
cd "$DIRNAME"

source ./venv/bin/activate

exec uvicorn worker:app --host 0.0.0.0 --port 8001 --workers 4
