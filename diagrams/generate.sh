#!/bin/bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
OUTPUT="$SCRIPT_DIR/output"
mkdir -p "$OUTPUT"

echo "=== Graphviz (кооперация) ==="
for f in "$SCRIPT_DIR"/graphviz/*.dot; do
    name=$(basename "${f%.dot}")
    echo "  $name.dot → ${name}.svg"
    dot -Tsvg "$f" -o "$OUTPUT/${name}.svg"
done

echo "=== Mermaid (sequence + state) ==="
for f in "$SCRIPT_DIR"/mermaid/*.mmd; do
    name=$(basename "${f%.mmd}")
    echo "  $name.mmd → ${name}.svg"
    mmdc -i "$f" -o "$OUTPUT/${name}.svg" -q
done

echo ""
echo "Готово. SVG в $OUTPUT:"
ls -1 "$OUTPUT"/
