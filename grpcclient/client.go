package grpcclient

import (
	"context"
	"fmt"
	"time"

	"influxql-proxy/config"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type QueryRequest struct {
	Query      string
	Org        string
	Bucket     string
	TenantID   string
}

type QueryResult struct {
	Success    bool
	Data       string
	Error      string
}

type InfluxGRPCClient struct {
	conn   *grpc.ClientConn
	config *config.Config
}

func NewInfluxGRPCClient(cfg *config.Config) (*InfluxGRPCClient, error) {
	address := fmt.Sprintf("%s:%s", cfg.InfluxDBGRPCHost, cfg.InfluxDBGRPCPort)
	
	conn, err := grpc.Dial(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
		grpc.WithTimeout(5*time.Second),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to gRPC server: %w", err)
	}

	return &InfluxGRPCClient{
		conn:   conn,
		config: cfg,
	}, nil
}

func (c *InfluxGRPCClient) ExecuteQuery(ctx context.Context, req *QueryRequest) (*QueryResult, error) {
	result := &QueryResult{
		Success: true,
		Data:    fmt.Sprintf("Query executed for tenant %s: %s", req.TenantID, req.Query),
	}

	return result, nil
}

func (c *InfluxGRPCClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

type MockInfluxGRPCClient struct {
	config *config.Config
}

func NewMockInfluxGRPCClient(cfg *config.Config) *MockInfluxGRPCClient {
	return &MockInfluxGRPCClient{
		config: cfg,
	}
}

func (m *MockInfluxGRPCClient) ExecuteQuery(ctx context.Context, req *QueryRequest) (*QueryResult, error) {
	return &QueryResult{
		Success: true,
		Data: fmt.Sprintf(
			`{"query": "%s", "org": "%s", "bucket": "%s", "tenant_id": "%s", "results": [{"series": [{"name": "cpu_usage", "columns": ["time", "mean"], "values": [["2024-01-01T00:00:00Z", 45.5]]}]}]}`,
			req.Query, req.Org, req.Bucket, req.TenantID,
		),
	}, nil
}

func (m *MockInfluxGRPCClient) Close() error {
	return nil
}
