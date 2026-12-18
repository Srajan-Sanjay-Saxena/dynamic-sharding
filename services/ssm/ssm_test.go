package ssm

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsssm "github.com/aws/aws-sdk-go-v2/service/ssm"
	"github.com/aws/aws-sdk-go-v2/service/ssm/types"
)

const prodPath = "/dynamic-sharding/production"

// fakeSSM serves pre-built pages and records the requests it received.
type fakeSSM struct {
	pages []*awsssm.GetParametersByPathOutput
	err   error
	calls []awsssm.GetParametersByPathInput
}

func (f *fakeSSM) GetParametersByPath(_ context.Context, in *awsssm.GetParametersByPathInput, _ ...func(*awsssm.Options)) (*awsssm.GetParametersByPathOutput, error) {
	f.calls = append(f.calls, *in)
	if f.err != nil {
		return nil, f.err
	}
	return f.pages[len(f.calls)-1], nil
}

func param(name, value string) types.Parameter {
	return types.Parameter{Name: aws.String(name), Value: aws.String(value)}
}

func TestEnvName_MapsSSMNamesToEnvVarNames(t *testing.T) {
	cases := map[string]string{
		prodPath + "/db/shard_dsns":     "DB_SHARD_DSNS",
		prodPath + "/etcd/endpoints":    "ETCD_ENDPOINTS",
		prodPath + "/etcd/dial-timeout": "ETCD_DIAL_TIMEOUT",
		prodPath + "/server/port":       "SERVER_PORT",
		prodPath + "/etcd/dial.timeout": "ETCD_DIAL_TIMEOUT",
	}
	for name, want := range cases {
		if got := envName(prodPath, name); got != want {
			t.Errorf("envName(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestSourceValues_ReadsEveryPageRecursivelyWithDecryption(t *testing.T) {
	client := &fakeSSM{pages: []*awsssm.GetParametersByPathOutput{
		{Parameters: []types.Parameter{param(prodPath+"/db/shard_dsns", "postgres://a|postgres://b")}, NextToken: aws.String("page-2")},
		{Parameters: []types.Parameter{param(prodPath+"/etcd/endpoints", "etcd-1:2379,etcd-2:2379")}},
	}}
	src := NewWithClient(client, prodPath)

	got, err := src.Values(context.Background())
	if err != nil {
		t.Fatalf("Values: %v", err)
	}

	if got["DB_SHARD_DSNS"] != "postgres://a|postgres://b" || got["ETCD_ENDPOINTS"] != "etcd-1:2379,etcd-2:2379" {
		t.Fatalf("values from both pages missing: %v", got)
	}
	if len(client.calls) != 2 {
		t.Fatalf("made %d SSM calls, want 2 (one per page)", len(client.calls))
	}
	first, second := client.calls[0], client.calls[1]
	if aws.ToString(first.Path) != prodPath || !aws.ToBool(first.Recursive) || !aws.ToBool(first.WithDecryption) {
		t.Fatalf("first call must be recursive and decrypted on the environment path: %+v", first)
	}
	if aws.ToString(second.NextToken) != "page-2" {
		t.Fatalf("second call must continue from the first page's token, got %q", aws.ToString(second.NextToken))
	}
}

func TestSourceValues_WhenNoParametersExist_ReturnsError(t *testing.T) {
	src := NewWithClient(&fakeSSM{pages: []*awsssm.GetParametersByPathOutput{{}}}, "/dynamic-sharding/staging")

	if _, err := src.Values(context.Background()); err == nil {
		t.Fatal("an empty result (wrong path or missing permission) must be an error")
	}
}

func TestSourceValues_WhenAWSFails_ReturnsTheError(t *testing.T) {
	boom := errors.New("AccessDeniedException")
	src := NewWithClient(&fakeSSM{err: boom}, prodPath)

	if _, err := src.Values(context.Background()); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want it to wrap %v", err, boom)
	}
}
