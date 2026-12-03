# Update notes

- Added a dedicated first-join welcome DM for the server owner, including the role hierarchy setup steps shown in the supplied BLACKRIFT reference.
- Added a separate private new-server alert for `BOT_OWNER_ID`, including server name/ID, owner, and member count.
- Added explicit logging when either DM cannot be opened or sent; Discord privacy settings can block DMs.
- Wired `SUPPORT_SERVER_INVITE` and `BOT_INVITE_URL` environment values as defaults when database global settings are blank.
- Updated Docker build steps to download modules before compiling and removed `go mod tidy` from the image build.
- Expanded deployment and Discord-intent documentation.
- Game features were not added.

## Validation status

`gofmt` was run on changed Go files. `go test ./...` could not be completed in this environment because Go dependencies were not cached and outbound access to `proxy.golang.org` was unavailable. Run `go test ./...` in an environment with Go module network access before production deployment.
