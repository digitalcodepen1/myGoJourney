#!/bin/bash

interview_file="$(find . -type f -path '*/mystery/interviews/*' -exec grep -Il -i 'L337.*9' {} + | head -n1)"

export KEY_INTERVIEW="$(basename "$interview_file" | tr -dc '0-9')"

echo "$KEY_INTERVIEW"

cat "$interview_file"

echo "${MAIN_SUSPECT}"
