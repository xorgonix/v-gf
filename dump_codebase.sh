#!/bin/bash

OUTPUT="codebase_dump.txt"
> "$OUTPUT"

find_files() {
  find . -type f \( \
    -name "*.go" -o \
    -name "*.html" -o \
    -name "*.js" -o \
    -name "*.css" -o \
    -name "*.tmpl" \
  \) \
  -not -path "./.history/*" \
  -not -path "./deck/*" \
  -not -path "./Docs/*" \
  -not -path "./.go*" \
  -not -path "./.git/*" \
  -not -name "$OUTPUT" \
  -not -name "pocketbase.exe" \
  -not -name "texting-dojo.exe" \
  | sort
}

for f in $(find_files); do
  echo "===== $f =====" >> "$OUTPUT"
  cat "$f" >> "$OUTPUT"
  echo "" >> "$OUTPUT"
  echo "" >> "$OUTPUT"
done

echo "Done. Output: $OUTPUT"
echo "Files included:"
find_files | wc -l
