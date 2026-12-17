#!/usr/bin/env sh
# Runs every Test of the Repository: the Server in Python, the Front in JS.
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

"$PYTHON" -m pip install -q -r bff/requirements-dev.txt

export MUCHI_ENV="${MUCHI_ENV:-development}"
export MUCHI_API_URL="${MUCHI_API_URL:-http://127.0.0.1:8080/v1}"
export MUCHI_API_TOKEN="${MUCHI_API_TOKEN:-test-token}"

echo "== Python"
PYTHONPATH=bff "$PYTHON" -m pytest -q bff/tests "$@"

echo "== JavaScript"
# Sin Dependencias instaladas no hay Runner: `npm ci` las Trae una vez y el
# Script Sigue sirviendo en una Copia recién clonada.
if [ ! -d frontend/node_modules ]; then npm --prefix frontend ci; fi
npm --prefix frontend run test
