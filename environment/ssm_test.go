package environment

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	"github.com/aws/aws-sdk-go-v2/service/ssm/types"
)

// fakeSSM serves pre-built pages and records the requests it received.
type fakeSSM struct {
	pages []*ssm.GetParametersByPathOutput
	err   error
	calls []ssm.GetParametersByPathInput
}

func (f *fakeSSM) GetParametersByPath(_ context.Context, in *ssm.GetParametersByPathInput, _ ...func(*ssm.Options)) (*ssm.GetParametersByPathOutput, error) {
	f.calls = append(f.calls, *in)
	if f.err != nil {
		return nil, f.err
	}
	return f.pages[len(f.calls)-1], nil
}

func param(name, value string) types.Parameter {
	return types.Parameter{Name: aws.String(name), Value: aws.String(value)}
}

func TestParameterPath_IncludesTheEnvironment(t *testing.T) {
	if got := ParameterPath(Production); got != "/dynamic-sharding/production" {
		t.Fatalf("got %q", got)
	}
}

func TestEnvName_MapsSSMNamesToEnvVarNames(t *testing.T) {
	const path = "/dynamic-sharding/production"
	cases := map[string]string{
		"/dynamic-sharding/production/db/shard_dsns":     "DB_SHARD_DSNS",
		"/dynamic-sharding/production/etcd/endpoints":    "ETCD_ENDPOINTS",
		"/dynamic-sharding/production/etcd/dial-timeout": "ETCD_DIAL_TIMEOUT",
		"/dynamic-sharding/production/server/port":       "SERVER_PORT",
		"/dynamic-sharding/production/etcd/dial.timeout": "ETCD_DIAL_TIMEOUT",
	}
	for name, want := range cases {
		if got := envName(path, name); got != want {
			t.Errorf("envName(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestSSMSourceValues_ReadsEveryPageRecursivelyWithDecryption(t *testing.T) {
	client := &fakeSSM{pages: []*ssm.GetParametersByPathOutput{
		{Parameters: []types.Parameter{param("/dynamic-sharding/production/db/shard_dsns", "postgres://a|postgres://b")}, NextToken: aws.String("page-2")},
		{Parameters: []types.Parameter{param("/dynamic-sharding/production/etcd/endpoints", "etcd-1:2379,etcd-2:2379")}},
	}}
	src := &ssmSource{client: client, path: ParameterPath(Production)}

	got, err := src.values(context.Background())
	if err != nil {
		t.Fatalf("values: %v", err)
	}

	if got["DB_SHARD_DSNS"] != "postgres://a|postgres://b" || got["ETCD_ENDPOINTS"] != "etcd-1:2379,etcd-2:2379" {
		t.Fatalf("values from both pages missing: %v", got)
	}
	if len(client.calls) != 2 {
		t.Fatalf("made %d SSM calls, want 2 (one per page)", len(client.calls))
	}
	first, second := client.calls[0], client.calls[1]
	if aws.ToString(first.Path) != "/dynamic-sharding/production" || !aws.ToBool(first.Recursive) || !aws.ToBool(first.WithDecryption) {
		t.Fatalf("first call must be recursive and decrypted on the environment path: %+v", first)
	}
	if aws.ToString(second.NextToken) != "page-2" {
		t.Fatalf("second call must continue from the first page's token, got %q", aws.ToString(second.NextToken))
	}
}

func TestSSMSourceValues_WhenNoParametersExist_ReturnsError(t *testing.T) {
	src := &ssmSource{client: &fakeSSM{pages: []*ssm.GetParametersByPathOutput{{}}}, path: ParameterPath(Staging)}

	if _, err := src.values(context.Background()); err == nil {
		t.Fatal("an empty result (wrong path or missing permission) must be an error")
	}
}

func TestSSMSourceValues_WhenAWSFails_ReturnsTheError(t *testing.T) {
	boom := errors.New("AccessDeniedException")
	src := &ssmSource{client: &fakeSSM{err: boom}, path: ParameterPath(Production)}

	if _, err := src.values(context.Background()); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want it to wrap %v", err, boom)
	}
}
