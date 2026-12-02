## Summary

<!-- Explain what this pull request changes and why. -->

## Testing

<!-- List the commands you ran and their results, and note anything not run. -->

## Checklist

- [ ] Targets `main` and keeps changes focused on one topic
- [ ] Adds or updates tests covering the change
- [ ] Updates `docs/`, `README.md`, or `CHANGELOG.md` if behavior or operator workflow changed
- [ ] `npm run check` and `npm audit --audit-level=low` pass
- [ ] `go mod tidy -diff`, `go vet ./...`, and `go test -count=1 -race -shuffle=on ./...` pass
- [ ] Container checks (`docker compose config --quiet`, `docker build --check .`) pass when changing `Dockerfile`, `compose.yaml`, or workflows
