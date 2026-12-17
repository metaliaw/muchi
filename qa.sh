#!/usr/bin/env sh
# Runs black-box QA suites against MUCHI_API_URL (or backend/.env).
set -eu
cd -- "$(dirname -- "$0")"

PYTHON=python3
if [ -x .venv/bin/python ]; then
	PYTHON=.venv/bin/python
elif [ -x .venv/Scripts/python.exe ]; then
	PYTHON=.venv/Scripts/python.exe
elif ! "$PYTHON" --version >/dev/null 2>&1; then
	PYTHON=python
fi

exec "$PYTHON" tools/qa/run.py "$@"
