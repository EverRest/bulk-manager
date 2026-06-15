#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"

YAML="${ROOT}/api/openapi.yaml"
JSON="${ROOT}/api/openapi.json"

if [[ ! -f "$YAML" ]]; then
	echo "Missing $YAML"
	exit 1
fi

if python3 -c "import yaml" 2>/dev/null; then
	python3 -c "
import json, yaml, pathlib
spec = yaml.safe_load(pathlib.Path('${YAML}').read_text())
pathlib.Path('${JSON}').write_text(json.dumps(spec, indent=2) + '\n')
print('Wrote ${JSON}')
"
else
	echo "PyYAML not installed; skipping openapi.json (yaml spec is sufficient)."
	echo "Install: pip install pyyaml  OR  use Swagger UI with openapi.yaml"
	exit 0
fi
