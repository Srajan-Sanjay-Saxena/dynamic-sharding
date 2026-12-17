package environment

import (
	"errors"
	"fmt"
	"time"
)

// EtcdConfig: the etcd cluster that holds the shard directory (ETCD_*).
type EtcdConfig struct {
	// host:port of each etcd member, separated by ",".
	Endpoints   []string      `env:"ENDPOINTS,required,notEmpty" envSeparator:","`
	DialTimeout time.Duration `env:"DIAL_TIMEOUT" envDefault:"5s"`
}

func (e EtcdConfig) validate() error {
	var errs []error
	if len(e.Endpoints) < 1 {
		errs = append(errs, errors.New("ETCD_ENDPOINTS must list at least one endpoint"))
	}
	if e.DialTimeout <= 0 {
		errs = append(errs, fmt.Errorf("ETCD_DIAL_TIMEOUT must be greater than 0, got %s", e.DialTimeout))
	}
	return errors.Join(errs...)
}
