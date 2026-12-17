#!/usr/bin/env bash
set -euo pipefail

# Initialize a flag to track if any filenames are not in kebab-case
found_non_kebab_case=false

# Loop through all .js files in the current directory and subdirectories
for file in $(find ./K6 -name node_modules -prune -o -type f -name "*.js" -print); do
  # Extract the filename from the full path
  filename=$(basename "$file")

  # Check if the filename is not in kebab-case format
  if [[ ! "$filename" =~ ^[a-z0-9]+(-[a-z0-9]+)*(\.[a-z0-9]+(-[a-z0-9]+)*)*\.js$ ]]; then
    echo "Filename not in kebab-case: $file"
    found_non_kebab_case=true
  fi
done

# Exit with error code 1 if any non-kebab-case filenames were found
if [ "$found_non_kebab_case" = true ]; then
  exit 1
fi

# Makes the manifests for every config file with testudo, which checks the
# file and makes the k6 archive of each test in it. testudo and k6 must be on
# PATH. testudo empties .build/, .conf/, .dist/ and .cronjobs/ here first.
shopt -s globstar nullglob
failed=()
for file in K6/{api,browser}/**/{functional,healthcheck,smoke,browser,breakpoint}.yaml; do
  echo "Validating $file"
  testudo k6 generate "$file" || failed+=("$file")
done
rm -rf .build/ .conf/ .dist/ .cronjobs/

if [ ${#failed[@]} -gt 0 ]; then
  printf 'Could not make the manifests for %s\n' "${failed[@]}"
  exit 1
fi
