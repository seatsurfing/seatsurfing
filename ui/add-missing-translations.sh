#!/bin/bash
# add-missing-translations.sh
#
# PURPOSE:
#   Ensures all translation files have the same keys as the master English file
#   (i18n/translations.en-GB.json).
#
# IMPORTANT INSTRUCTIONS FOR CONTRIBUTORS:
#   ------------------------------------------
#   This script ONLY copies missing keys from the English file as a placeholder.
#   It does NOT translate them.
#
#   Whenever you add a new translation key to translations.en-GB.json or update
#   an existing one, you MUST:
#
#   1. Run this script to propagate the key to all language files.
#   2. Manually add/update the corresponding translation in EVERY destination
#      language file (except en-GB and en-US which are English variants).
#   3. Double-check the correctness of each translation to ensure it is:
#      - Accurate and faithful to the English meaning
#      - Not offensive or culturally insensitive
#      - Not ambiguous (could be misinterpreted)
#      - Consistent with existing translations in the same file
#      - Appropriate for the target locale (e.g. fr-CA vs fr may differ)
#
#   DO NOT leave English placeholder values in non-English files. Untranslated
#   strings degrade the user experience and may confuse or offend users.
#
# USAGE:
#   cd ui/
#   ./add-missing-translations.sh
#
#   After running, review the output and translate any newly added keys.

set -e

MASTER_FILE="i18n/translations.en-GB.json"

KEYS=$(jq -r 'keys[]' "$MASTER_FILE")

for file in $(find i18n/ -name "translations.*.json" -not -name "translations.en-GB.json"); do
    FOUND=$(jq -r 'keys[]' "$file")
    echo "Checking file: $file";
    cp "$file" "$file.tmp";
    for key in $KEYS; do
        if [[ ! " ${FOUND[*]} " =~ [[:space:]]${key}[[:space:]] ]]; then
            val=$(jq -r --arg key "$key" '.[$key]' "$MASTER_FILE")
            echo "  WARNING: Adding missing key '$key' = '$val' to $file (NOT TRANSLATED - needs manual translation!)";
            jq --arg key "$key" --arg val "$val" '.[$key] = $val' "$file.tmp" > "$file.2.tmp" && mv "$file.2.tmp" "$file.tmp";
        fi
    done
    mv "$file.tmp" "$file";
done

echo ""
echo "Done. REMINDER: Any keys marked as 'NOT TRANSLATED' above must be manually"
echo "translated in each language file. Do not commit untranslated placeholders."
