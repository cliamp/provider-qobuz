# Qobuz for cliamp

Install this standalone WebAssembly provider with a cliamp build that supports external Wasm providers. The repository includes `qobuz.wasm`.

```sh
cliamp plugins install cliamp/provider-qobuz
cliamp plugins setup qobuz
cliamp --provider qobuz
```

Supply your registered Qobuz application ID and secret. Set the private key if the OAuth exchange for your application needs one. Select the provider and press Enter to authorize it in the browser. Use a numeric `quality` such as `6` for FLAC. Playback requires an eligible subscription.

## Configuration

Use `[plugins.qobuz]` in `config.toml` for ordinary settings. `cliamp plugins setup qobuz` puts secret values in the plugin credential store. Restart cliamp after setup.

| Key | Storage |
|---|---|
| `app_id` | Plugin config |
| `app_secret` | Credential store |
| `private_key` | Credential store |
| `quality` | Plugin config |

The module requests these permissions: `provider`, `http`, `credentials`, `browser`. Inspect `plugin.json` for all features.

## Build and test

Use Go 1.26.11 and the cliamp CLI. The SDK and service code are in this repository. The build does not need a cliamp checkout.

```sh
make check
cliamp plugins install ./qobuz.wasm
```

The unit tests use local fixtures and no personal account. To update an installation from GitHub, run `cliamp plugins update qobuz`.

## License

The source derives from the cliamp provider. See [LICENSE](LICENSE).
