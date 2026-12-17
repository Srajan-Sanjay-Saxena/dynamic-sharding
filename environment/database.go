package environment

import (
	"errors"
	"fmt"
)

// DatabaseConfig: the PostgreSQL shards (DB_*).
type DatabaseConfig struct {
	// One DSN per shard, separated by "|". The position is the shard's index.
	// Contains passwords: never log it (String hides it).
	ShardDSNs []string `env:"SHARD_DSNS,required,notEmpty" envSeparator:"|"`
	// Fixed number of virtual buckets. Choose it once: changing it moves every key.
	BucketCount int `env:"BUCKET_COUNT" envDefault:"1024"`
	// Connections per shard on this instance.
	PoolSize int `env:"POOL_SIZE" envDefault:"7"`
}

func (d DatabaseConfig) validate() error {
	var errs []error
	if len(d.ShardDSNs) < 1 {
		errs = append(errs, errors.New("DB_SHARD_DSNS must list at least one shard"))
	}
	if d.BucketCount < len(d.ShardDSNs) {
		errs = append(errs, fmt.Errorf("DB_BUCKET_COUNT (%d) must be at least the number of shards (%d)", d.BucketCount, len(d.ShardDSNs)))
	}
	if d.PoolSize < 1 {
		errs = append(errs, fmt.Errorf("DB_POOL_SIZE must be at least 1, got %d", d.PoolSize))
	}
	return errors.Join(errs...)
}

// String keeps the DSNs (and their passwords) out of logs, including %v and %+v of Config.
func (d DatabaseConfig) String() string {
	return fmt.Sprintf("{shards:%d bucket_count:%d pool_size:%d dsns:[redacted]}", len(d.ShardDSNs), d.BucketCount, d.PoolSize)
}
