// Package ssm reads configuration values from AWS SSM Parameter Store.
package ssm

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	awsssm "github.com/aws/aws-sdk-go-v2/service/ssm"
)

// Source loads every parameter under one path (recursively, decrypted) and
// returns them keyed by environment-variable name.
type Source struct {
	client awsssm.GetParametersByPathAPIClient
	path   string
}

// New uses the default AWS credential chain and region
// (AWS_REGION, AWS_PROFILE, instance/task role, ...).
func New(ctx context.Context, path string) (*Source, error) {
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("load AWS config: %w", err)
	}
	return NewWithClient(awsssm.NewFromConfig(awsCfg), path), nil
}

// NewWithClient uses a ready client (tests, or a client with custom options).
func NewWithClient(client awsssm.GetParametersByPathAPIClient, path string) *Source {
	return &Source{client: client, path: path}
}

// Values reads all parameters under the path, following every page.
//
//	/dynamic-sharding/production/db/shard_dsns  →  DB_SHARD_DSNS
func (s *Source) Values(ctx context.Context) (map[string]string, error) {
	pages := awsssm.NewGetParametersByPathPaginator(s.client, &awsssm.GetParametersByPathInput{
		Path:           aws.String(s.path),
		Recursive:      aws.Bool(true),
		WithDecryption: aws.Bool(true), // SecureString values (DSNs with passwords)
	})

	out := make(map[string]string)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("read SSM parameters under %s: %w", s.path, err)
		}
		for _, p := range page.Parameters {
			out[envName(s.path, aws.ToString(p.Name))] = aws.ToString(p.Value)
		}
	}

	// An empty result almost always means a wrong path or missing permissions.
	if len(out) == 0 {
		return nil, fmt.Errorf("no SSM parameters found under %s", s.path)
	}
	return out, nil
}

var nameReplacer = strings.NewReplacer("/", "_", "-", "_", ".", "_")

// envName turns a parameter name into an environment-variable name:
// strip the path, join the remaining segments with "_", upper-case.
func envName(path, name string) string {
	rel := strings.Trim(strings.TrimPrefix(name, path), "/")
	return strings.ToUpper(nameReplacer.Replace(rel))
}
