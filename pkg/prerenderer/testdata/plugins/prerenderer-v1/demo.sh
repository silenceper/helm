#!/bin/bash
# Pre-renderer demo plugin
# This plugin prints the received content and returns it unchanged

set -e

# Read JSON input from stdin
INPUT_JSON=$(cat)

# Print the received content
echo "=== Pre-Renderer Demo: Received Content ===" >&2
echo "" >&2
echo "Input JSON:" >&2
echo "$INPUT_JSON" | jq '.' >&2 || echo "$INPUT_JSON" >&2
echo "" >&2

# Parse the JSON to extract components
CHART_TEMPLATES=$(echo "$INPUT_JSON" | jq -r '.chartTemplates' 2>/dev/null || echo "[]")
VALUES=$(echo "$INPUT_JSON" | jq -r '.values' 2>/dev/null || echo "{}")
CHART_METADATA=$(echo "$INPUT_JSON" | jq -r '.chartMetadata' 2>/dev/null || echo "{}")
EXTRA_ARGS=$(echo "$INPUT_JSON" | jq -r '.extraArgs[]?' 2>/dev/null || echo "")

echo "=== Parsed Components ===" >&2
echo "" >&2

echo "Chart Templates (count):" >&2
echo "$CHART_TEMPLATES" | jq 'length' >&2 || echo "0" >&2
echo "" >&2

echo "Values:" >&2
echo "$VALUES" | jq '.' >&2 || echo "$VALUES" >&2
echo "" >&2

echo "Chart Metadata:" >&2
echo "$CHART_METADATA" | jq '.' >&2 || echo "$CHART_METADATA" >&2
echo "" >&2

if [ -n "$EXTRA_ARGS" ]; then
  echo "Extra Args:" >&2
  echo "$EXTRA_ARGS" >&2
  echo "" >&2
fi

# Print template details
echo "=== Template Details ===" >&2
TEMPLATE_COUNT=$(echo "$CHART_TEMPLATES" | jq 'length' 2>/dev/null || echo "0")
if [ "$TEMPLATE_COUNT" -gt 0 ]; then
  echo "Templates:" >&2
  echo "$CHART_TEMPLATES" | jq -r '.[] | "  - \(.name)"' >&2
  echo "" >&2
fi

# Return the input unchanged (no modifications)
OUTPUT_JSON=$(cat <<EOF
{
  "chartTemplates": $CHART_TEMPLATES,
  "values": $VALUES
}
EOF
)

echo "$OUTPUT_JSON"
