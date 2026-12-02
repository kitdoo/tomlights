package appconfig

import (
	"fmt"

	"github.com/go-ozzo/ozzo-validation/v4"

	"github.com/altessa-s/go-atlas/config"
	"github.com/altessa-s/go-atlas/config/loader"
	"github.com/altessa-s/go-atlas/config/loader/backend/yaml3"
	"github.com/altessa-s/go-atlas/core/runtime/appinfo"
)

// Config is the top-level configuration of the service. Node, MongoDB,
// Grpc, and App are required at boot; every other subsystem is optional
// and is silently skipped when its section is absent.
type Config struct {
	// Logger configuration for the service.
	Logger *config.Logger `yaml:"logger" default:"-"`

	// Node-specific configuration (node id, regions).
	Node *config.Node `yaml:"node" default:"-"`

	// MongoDB is the primary persistence backend.
	MongoDB *config.Mongodb `yaml:"mongodb" default:"-"`

	// Grpc is the gRPC server configuration.
	Grpc *config.Grpc `yaml:"grpc"`

	// Http is the HTTP server configuration (probes, metrics, plain-HTTP
	// endpoints).
	Http *config.Http `yaml:"http" default:"-"`

	// TlsProvider holds the TLS certificate provider configuration.
	TlsProvider *config.TlsProvider `yaml:"tlsProvider" default:"-"`

	// Observability bundles metrics + tracing collectors.
	Observability *config.Observability `yaml:"observability" default:"-"`

	// App holds business-domain configuration that has no go-atlas infra
	// counterpart (admin login, uploads, prices, outbound email). Required:
	// app.admin carries the only login.
	App *AppConfig `yaml:"app" default:"-"`
}

// Load reads YAML configuration from filePath (file or directory) and
// merges environment overrides on top (e.g. MONGODB__HOSTS, APP__SMTP__HOST).
func Load(filePath string) (*Config, error) {
	opts := []loader.Option{
		loader.WithEnvPrefix(appinfo.EnvPrefix),
	}

	if filePath != "" {
		opts = append(opts, loader.WithPath(filePath))
	}

	cfg := loader.New(&yaml3.Backend{}, opts...)
	if _, err := cfg.Load((*Config)(nil)); err != nil {
		return nil, err
	}

	conf, ok := cfg.Config().(*Config)
	if !ok {
		return nil, fmt.Errorf("unexpected config type: %T", cfg.Config())
	}

	if err := conf.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return conf, nil
}

// Validate enforces presence of the required sections.
func (c *Config) Validate() error {
	return config.ValidateStruct(c,
		validation.Field(&c.Logger, validation.NilOrNotEmpty),
		validation.Field(&c.Node, validation.Required),
		validation.Field(&c.MongoDB, validation.Required),
		validation.Field(&c.Grpc, validation.Required),
		validation.Field(&c.Http, validation.NilOrNotEmpty),
		validation.Field(&c.Observability, validation.NilOrNotEmpty),
		validation.Field(&c.App, validation.Required),
	)
}

// IsTlsProviderConfigured reports whether the TLS provider section is present.
func (c *Config) IsTlsProviderConfigured() bool { return c.TlsProvider != nil }
