package temporal

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/interceptor"
	"go.temporal.io/sdk/log"
)

type Config struct {
	Host      string // default: localhost:7233
	Namespace string // default: "default"

	// TLS (optional)
	CertFile string
	KeyFile  string
	CAFile   string

	Logger       log.Logger
	Interceptors []interceptor.ClientInterceptor
}

type Client struct {
	client.Client
}

func NewClient(cfg Config) (*Client, error) {
	if cfg.Host == "" {
		cfg.Host = "localhost:7233"
	}
	if cfg.Namespace == "" {
		cfg.Namespace = "default"
	}

	opts := client.Options{
		HostPort:     cfg.Host,
		Namespace:    cfg.Namespace,
		Logger:       cfg.Logger,
		Interceptors: cfg.Interceptors,
	}

	if cfg.CertFile != "" && cfg.KeyFile != "" {
		tlsCfg, err := loadTLS(cfg.CertFile, cfg.KeyFile, cfg.CAFile)
		if err != nil {
			return nil, fmt.Errorf("temporal: tls: %w", err)
		}
		opts.ConnectionOptions = client.ConnectionOptions{TLS: tlsCfg}
	}

	c, err := client.Dial(opts)
	if err != nil {
		return nil, fmt.Errorf("temporal: dial: %w", err)
	}

	return &Client{Client: c}, nil
}

func loadTLS(certFile, keyFile, caFile string) (*tls.Config, error) {
	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, fmt.Errorf("load key pair: %w", err)
	}

	tlsCfg := &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	}

	if caFile != "" {
		ca, err := os.ReadFile(caFile)
		if err != nil {
			return nil, fmt.Errorf("read ca: %w", err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(ca) {
			return nil, fmt.Errorf("invalid ca certificate")
		}
		tlsCfg.RootCAs = pool
	}

	return tlsCfg, nil
}
