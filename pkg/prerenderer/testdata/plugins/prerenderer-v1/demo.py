#!/usr/bin/env python3
"""
Pre-renderer demo plugin (Python version)
This plugin prints the received content and returns it unchanged
"""

import json
import sys
import base64

def main():
    # Read JSON input from stdin
    try:
        input_data = json.load(sys.stdin)
    except json.JSONDecodeError as e:
        print(f"Error parsing JSON input: {e}", file=sys.stderr)
        sys.exit(1)
    
    # Print the received content
    print("=== Pre-Renderer Demo: Received Content ===", file=sys.stderr)
    print("", file=sys.stderr)
    print("Input JSON:", file=sys.stderr)
    print(json.dumps(input_data, indent=2, ensure_ascii=False), file=sys.stderr)
    print("", file=sys.stderr)
    
    # Extract components
    chart_templates = input_data.get('chartTemplates', [])
    values = input_data.get('values', {})
    chart_metadata = input_data.get('chartMetadata', {})
    extra_args = input_data.get('extraArgs', [])
    
    print("=== Parsed Components ===", file=sys.stderr)
    print("", file=sys.stderr)
    
    print(f"Chart Templates (count): {len(chart_templates)}", file=sys.stderr)
    print("", file=sys.stderr)
    
    print("Values:", file=sys.stderr)
    print(json.dumps(values, indent=2, ensure_ascii=False), file=sys.stderr)
    print("", file=sys.stderr)
    
    print("Chart Metadata:", file=sys.stderr)
    print(json.dumps(chart_metadata, indent=2, ensure_ascii=False), file=sys.stderr)
    print("", file=sys.stderr)
    
    if extra_args:
        print(f"Extra Args: {extra_args}", file=sys.stderr)
        print("", file=sys.stderr)
    
    # Print template details
    print("=== Template Details ===", file=sys.stderr)
    if chart_templates:
        print("Templates:", file=sys.stderr)
        for i, template in enumerate(chart_templates):
            template_name = template.get('name', 'unknown')
            data_size = len(template.get('data', ''))
            print(f"  [{i+1}] {template_name} (data size: {data_size} bytes)", file=sys.stderr)
        print("", file=sys.stderr)
        
        # Decode and show sample template content (first template only)
        first_template = chart_templates[0]
        template_name = first_template.get('name', 'unknown')
        template_data_b64 = first_template.get('data', '')
        
        if template_data_b64:
            try:
                template_data = base64.b64decode(template_data_b64).decode('utf-8')
                print(f"=== Sample Template Content ({template_name}) ===", file=sys.stderr)
                # Show first 500 characters
                preview = template_data[:500]
                if len(template_data) > 500:
                    preview += "\n... (truncated)"
                print(preview, file=sys.stderr)
                print("", file=sys.stderr)
            except Exception as e:
                print(f"Error decoding template: {e}", file=sys.stderr)
                print("", file=sys.stderr)
    
    # Return the input unchanged (no modifications)
    output = {
        "chartTemplates": chart_templates,
        "values": values
    }
    
    # Output JSON to stdout (this is what Helm expects)
    print(json.dumps(output, ensure_ascii=False))
    sys.exit(0)

if __name__ == "__main__":
    main()
