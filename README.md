# Robin for Kite

[简体中文](README.zh-CN.md)

Track where your projects stand: milestones, requirements with their evidence, plan items and proposals, and what is waiting for you.

## Connect your account

Install the Robin plugin in Kite 0.53.0 or newer and sign in with your Lumenlan account once. Kite asks only for the `robin:mcp` permission. Reading runs directly; some actions ask you first every time.

## Develop

The plugin is remote only: there is no local program and no interface to build. Packaging uses Make, jq and zip.

- `make check` builds `dist/robin-<version>-any.zip`, runs the tests and checks the icon.
- To update the tool definitions, replace the entries in `testdata/tools.json` with what the service currently publishes, then run `make schemas`. Adding or removing a tool also means editing `plugin.json` and the table in `manifest_test.go`.

The release workflow can be run by hand as a rehearsal; it lists the files and their SHA-256 digests without publishing.

## License

[Apache-2.0](LICENSE)
