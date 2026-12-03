cat <<EOF >> buildinfo.json
{
    "version": "${1}",
    "commitHash": "${2}",
    "buildTime": "$(date --utc +%FT%TZ)"
}
EOF