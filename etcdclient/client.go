package etcdclient

import (
	"context"
	"errors"
	"fmt"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

var ErrClosed = errors.New("etcd client is closed")

type Config struct {
	Endpoints   []string
	DialTimeout time.Duration
}

type Client struct {
	client *clientv3.Client
}

type Registration struct {
	Key        string
	LeaseID    clientv3.LeaseID
	KeepAliveC <-chan *clientv3.LeaseKeepAliveResponse
}

func New(cfg Config) (*Client, error) {
	if len(cfg.Endpoints) == 0 {
		return nil, errors.New("etcd endpoints cannot be empty")
	}

	if cfg.DialTimeout <= 0 {
		cfg.DialTimeout = 5 * time.Second
	}

	etcdClient, err := clientv3.New(clientv3.Config{
		Endpoints:   cfg.Endpoints,
		DialTimeout: cfg.DialTimeout,
	})
	if err != nil {
		return nil, fmt.Errorf("create etcd client: %w", err)
	}

	return &Client{client: etcdClient}, nil
}

func (c *Client) Close() error {
	if c == nil || c.client == nil {
		return nil
	}

	return c.client.Close()
}

func (c *Client) Health(ctx context.Context) error {
	if c == nil || c.client == nil {
		return ErrClosed
	}

	_, err := c.client.Status(ctx, c.client.Endpoints()[0])
	if err != nil {
		return fmt.Errorf("etcd health check: %w", err)
	}

	return nil
}

// Put stores persistent metadata without a lease.
func (c *Client) Put(
	ctx context.Context,
	key string,
	value string,
) error {
	if c == nil || c.client == nil {
		return ErrClosed
	}

	if key == "" {
		return errors.New("etcd key cannot be empty")
	}

	_, err := c.client.Put(ctx, key, value)
	if err != nil {
		return fmt.Errorf("etcd put %q: %w", key, err)
	}

	return nil
}

// GrantLease creates a lease with the given TTL in seconds.
func (c *Client) GrantLease(
	ctx context.Context,
	ttl int64,
) (clientv3.LeaseID, error) {
	if c == nil || c.client == nil {
		return 0, ErrClosed
	}

	if ttl <= 0 {
		return 0, errors.New("lease TTL must be positive")
	}

	resp, err := c.client.Grant(ctx, ttl)
	if err != nil {
		return 0, fmt.Errorf("grant lease: %w", err)
	}

	return resp.ID, nil
}

// PutWithLease attaches a key to an existing lease.
func (c *Client) PutWithLease(
	ctx context.Context,
	key string,
	value string,
	leaseID clientv3.LeaseID,
) error {
	if c == nil || c.client == nil {
		return ErrClosed
	}

	if key == "" {
		return errors.New("etcd key cannot be empty")
	}

	_, err := c.client.Put(
		ctx,
		key,
		value,
		clientv3.WithLease(leaseID),
	)
	if err != nil {
		return fmt.Errorf("etcd put with lease %q: %w", key, err)
	}

	return nil
}

// KeepAlive continuously renews the given lease.
func (c *Client) KeepAlive(
	ctx context.Context,
	leaseID clientv3.LeaseID,
) (<-chan *clientv3.LeaseKeepAliveResponse, error) {
	if c == nil || c.client == nil {
		return nil, ErrClosed
	}

	ch, err := c.client.KeepAlive(ctx, leaseID)
	if err != nil {
		return nil, fmt.Errorf("start lease keepalive: %w", err)
	}

	return ch, nil
}

// RegisterInstance creates a lease-backed instance registration.
// The caller must keep ctx alive and monitor KeepAliveC.
func (c *Client) RegisterInstance(
	ctx context.Context,
	instanceID string,
	metadata string,
	ttl int64,
) (*Registration, error) {
	if instanceID == "" {
		return nil, errors.New("instance ID cannot be empty")
	}

	leaseID, err := c.GrantLease(ctx, ttl)
	if err != nil {
		return nil, err
	}

	key := "/instances/" + instanceID

	if err := c.PutWithLease(ctx, key, metadata, leaseID); err != nil {
		_, _ = c.client.Revoke(ctx, leaseID)
		return nil, err
	}

	keepAliveC, err := c.KeepAlive(ctx, leaseID)
	if err != nil {
		_, _ = c.client.Revoke(ctx, leaseID)
		return nil, err
	}

	return &Registration{
		Key:        key,
		LeaseID:    leaseID,
		KeepAliveC: keepAliveC,
	}, nil
}

// RevokeLease explicitly expires a lease and its attached keys.
func (c *Client) RevokeLease(
	ctx context.Context,
	leaseID clientv3.LeaseID,
) error {
	if c == nil || c.client == nil {
		return ErrClosed
	}

	_, err := c.client.Revoke(ctx, leaseID)
	if err != nil {
		return fmt.Errorf("revoke lease: %w", err)
	}

	return nil
}

// Get retrieves a value by key.
func (c *Client) Get(
	ctx context.Context,
	key string,
) (string, bool, error) {
	if c == nil || c.client == nil {
		return "", false, ErrClosed
	}

	resp, err := c.client.Get(ctx, key)
	if err != nil {
		return "", false, fmt.Errorf("etcd get %q: %w", key, err)
	}

	if len(resp.Kvs) == 0 {
		return "", false, nil
	}

	return string(resp.Kvs[0].Value), true, nil
}
