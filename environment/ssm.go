package environment

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
)

const ssmRoot = "/dynamic-sharding"

// ParameterPath is where an environment's parameters live in SSM Parameter Store:
//
//	/dynamic-sharding/production/db/shard_dsns   →  DB_SHARD_DSNS
//	/dynamic-sharding/production/etcd/endpoints  →  ETCD_ENDPOINTS
func ParameterPath(env Environment) string {
	return ssmRoot + "/" + string(env)
}

// ssmSource loads every parameter under one path (recursively, decrypted).
type ssmSource struct {
	client ssm.GetParametersByPathAPIClient
	path   string
}

// newSSMSource uses the default AWS credential chain and region
// (AWS_REGION, AWS_PROFILE, instance/task role, ...).
func newSSMSource(ctx context.Context, env Environment) (*ssmSource, error) {
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("load AWS config: %w", err)
	}
	return &ssmSource{client: ssm.NewFromConfig(awsCfg), path: ParameterPath(env)}, nil
}

func (s *ssmSource) values(ctx context.Context) (map[string]string, error) {
	pages := ssm.NewGetParametersByPathPaginator(s.client, &ssm.GetParametersByPathInput{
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

// envName turns an SSM parameter name into the environment-variable name the
// struct tags expect: strip the path, join the remaining segments with "_", upper-case.
//
//	/dynamic-sharding/production/db/shard_dsns  →  DB_SHARD_DSNS
func envName(path, name string) string {
	rel := strings.Trim(strings.TrimPrefix(name, path), "/")
	return strings.ToUpper(nameReplacer.Replace(rel))
}
