# dynamic-sharding

Application-level sharding for PostgreSQL where **shards can be added while the servers keep running**.

- Shard directory (bucket → shard) stored in **etcd**, watched by every app instance
- **Fixed virtual buckets**: `hash(key) % N`, only the bucket → shard mapping changes
- **Live migration** of a bucket range: copy, CDC catch-up, verify, freeze, flip, cleanup
- Go, Gin, GORM, PostgreSQL

Status: work in progress. Nothing is implemented yet.

Related: [high-throughput-signup](https://github.com/Srajan-Sanjay-Saxena/high-thorughput-signup), the service this is meant to plug into.

## Environment and configuration

The environment is chosen by the `--env` flag, then `GO_ENV`, then defaults to `development`. An unknown value is an error (a typo never falls back to development).

```bash
go run .                       # development
GO_ENV=staging go run .        # staging
go run . --env=production      # the flag wins over GO_ENV
```

| Environment | Configuration comes from |
|---|---|
| `development` | process environment variables, plus a local `.env` file (real variables win). See [`.env.example`](.env.example). |
| `staging`, `production` | **AWS SSM Parameter Store**, every parameter under `/dynamic-sharding/<env>/` (recursive, decrypted) |

Both sources produce the same `NAME → value` map and go through one parser, so the config structs and their tags exist once. The config is split by concern (`Server`, `Database`, `Etcd`), each with its own env prefix and its own validation.

An SSM parameter name becomes an environment-variable name by dropping the path, joining the segments with `_` and upper-casing:

| SSM parameter | Variable | Type |
|---|---|---|
| `/dynamic-sharding/production/db/shard_dsns` | `DB_SHARD_DSNS` | SecureString (contains passwords) |
| `/dynamic-sharding/production/db/bucket_count` | `DB_BUCKET_COUNT` | String |
| `/dynamic-sharding/production/etcd/endpoints` | `ETCD_ENDPOINTS` | String |

AWS credentials and region come from the default chain (`AWS_REGION`, `AWS_PROFILE`, an instance or task role, ...). The role needs `ssm:GetParametersByPath` on the path, and `kms:Decrypt` for SecureStrings.

Requires Go 1.26 (the module sets it; `GOTOOLCHAIN=auto` fetches it).

## License

[MIT](LICENSE)
