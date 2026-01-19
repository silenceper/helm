#!/bin/bash
# Pre-renderer demo plugin (simple version, no dependencies)
# This plugin prints the received content and returns it unchanged

# Read JSON input from stdin
INPUT_JSON=$(cat)

# Print the received content to stderr (so it doesn't interfere with JSON output)
echo "=== Pre-Renderer Demo: Received Content ===" >&2
echo "" >&2
echo "Input JSON:" >&2
echo "$INPUT_JSON" >&2
echo "" >&2

# Extract basic info using basic shell commands (no jq required)
# Count templates (rough estimate)
TEMPLATE_COUNT=$(echo "$INPUT_JSON" | grep -o '"name"' | wc -l || echo "0")
echo "=== Parsed Components ===" >&2
echo "Estimated Template Count: $TEMPLATE_COUNT" >&2
echo "" >&2

# Check if values exist
if echo "$INPUT_JSON" | grep -q '"values"'; then
  echo "Values: Present" >&2
else
  echo "Values: Not found" >&2
fi

# Check if chart metadata exists
if echo "$INPUT_JSON" | grep -q '"chartMetadata"'; then
  echo "Chart Metadata: Present" >&2
else
  echo "Chart Metadata: Not found" >&2
fi

# Check extra args
if echo "$INPUT_JSON" | grep -q '"extraArgs"'; then
  echo "Extra Args: Present" >&2
else
  echo "Extra Args: Not found" >&2
fi
echo "" >&2

# Return the input unchanged
# We need to extract chartTemplates and values from the input JSON
# Since we're not modifying anything, we can use a simple approach:
# Parse the JSON and reconstruct the output

# Simple JSON extraction (works for most cases)
# Extract chartTemplates array
CHART_TEMPLATES=$(echo "$INPUT_JSON" | sed -n 's/.*"chartTemplates":\s*\(\[.*\]\).*/\1/p' || echo "[]")

# Extract values object
VALUES=$(echo "$INPUT_JSON" | sed -n 's/.*"values":\s*\([^,}]*\).*/\1/p' || echo "{}")

# If sed extraction failed, try a different approach
if [ "$CHART_TEMPLATES" = "[]" ] && [ "$VALUES" = "{}" ]; then
  # Use Python if available for proper JSON parsing
  if command -v python3 &> /dev/null; then
    OUTPUT_JSON=$(echo "$INPUT_JSON" | python3 -c "
import json, sys
data = json.load(sys.stdin)
output = {
    'chartTemplates': data.get('chartTemplates', []),
    'values': data.get('values', {})
}
print(json.dumps(output))
")
    echo "$OUTPUT_JSON"
    exit 0
  fi
fi

# Fallback: return a minimal valid JSON
# This is a simple approach that should work for most cases
cat <<EOF
{
  "chartTemplates": $CHART_TEMPLATES,
  "values": $VALUES
}
EOF
