cat <<EOF >> version.json
{
    "version": "${1}",
    "commit_hash": "${2}",
    "time": "$(date --utc +%FT%TZ)"
}
EOF