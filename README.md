# dynamic-sharding

Application-level sharding for PostgreSQL where **shards can be added while the servers keep running**.

- Shard directory (bucket → shard) stored in **etcd**, watched by every app instance
- **Fixed virtual buckets**: `hash(key) % N`, only the bucket → shard mapping changes
- **Live migration** of a bucket range: copy, CDC catch-up, verify, freeze, flip, cleanup
- Go, Gin, GORM, PostgreSQL

Status: work in progress. Nothing is implemented yet.

Related: [high-throughput-signup](https://github.com/Srajan-Sanjay-Saxena/high-thorughput-signup), the service this is meant to plug into.

## License

[MIT](LICENSE)
