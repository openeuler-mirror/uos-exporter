package metrics

import (
	"os"
	"fmt"
	"log"
	"sync"
	"time"
	"reflect"
	"strconv"
	"strings"
	"net/url"
	"net/http"

	"github.com/pkg/errors"
	"github.com/hashicorp/consul/api"
	"gopkg.in/mcuadros/go-syslog.v2"
	"gopkg.in/mcuadros/go-syslog.v2/format"
	"github.com/prometheus/client_golang/prometheus"
)

const maxStaticLabels = 128

type ServiceInfo struct {
    Name string
    ID   string
}

type ConsulRegistrator struct {
	config    *Config
	client    *api.Client
	serviceID string
    serviceName string 
    logger     *log.Logger 
}

func LoadConfigItems(logger *Logger, opts *StartupFlags, cfg *Config) {
	if opts.ConfigFile != "" {
		logger.Infof("loading configuration file %s", opts.ConfigFile)
		if err := LoadConfigFile(logger, cfg, opts.ConfigFile); err != nil {
			logger.Fatal(err)
		}
	} else if err := LoadConfigFlagsInfo(cfg, opts); err != nil {
		logger.Fatal(err)
	}
	if opts.VerifyConfig {
		fmt.Printf("Configuration is valid")
		os.Exit(0)
	}
}

func NewConsulRegistrator(cfg *Config) (*ConsulRegistrator, error) {
    if cfg == nil {
        return nil, fmt.Errorf("configuration cannot be nil")
    }
    consulConfig, err := initConsulConfig(cfg)
    if err != nil {
        return nil, fmt.Errorf("failed to initialize consul config: %w", err)
    }
    client, err := createConsulClient(consulConfig)
    if err != nil {
        return nil, fmt.Errorf("failed to create consul client: %w", err)
    }
    serviceInfo, err := prepareServiceInfo(cfg)
    if err != nil {
        return nil, fmt.Errorf("failed to prepare service info: %w", err)
    }
    registrator := &ConsulRegistrator{
        config:     cfg,
        client:     client,
        serviceID:  serviceInfo.ID,
        serviceName: serviceInfo.Name,
        logger:     log.New(os.Stdout, "[ConsulRegistrator] ", log.LstdFlags),
    }
    if err := ValidateRegistrator(registrator); err != nil {
        return nil, fmt.Errorf("registrator validation failed: %w", err)
    }
    return registrator, nil
}

// initConsulConfig initializes and validates a Consul API configuration.
// It performs the following operations:
// 1. Validates input configuration
// 2. Creates a new Consul API config with default values
// 3. Configures HTTP transport settings
// 4. Validates required fields
//
// Parameters:
//   - cfg: Pointer to application configuration (required)
//
// Returns:
//   - *api.Config: Initialized Consul API configuration
//   - error: Detailed error message on failure
func initConsulConfig(cfg *Config) (*api.Config, error) {
    // ----------------------------
    // Input Validation
    // ----------------------------
    if isInvalidConsulConfig(cfg) {
        return nil, fmt.Errorf("consul configuration cannot be nil")
    }
    // ----------------------------
    // Configuration Initialization
    // ----------------------------
    consulConfig := createBaseConsulConfig(cfg)
    // ----------------------------
    // Transport Configuration
    // ----------------------------
    configureTransport(consulConfig)
    // ----------------------------
    // Final Validation
    // ----------------------------
    if err := validateConsulConfig(consulConfig); err != nil {
        return nil, err
    }
    return consulConfig, nil
}

// isInvalidConsulConfig checks if the input configuration is invalid
func isInvalidConsulConfig(cfg *Config) bool {
    return reflect.ValueOf(cfg.Consul).IsZero()
}

// createBaseConsulConfig creates the base Consul API configuration
func createBaseConsulConfig(cfg *Config) *api.Config {
    return &api.Config{
        Address:    getConsulAddress(cfg),
        Datacenter: getConsulDatacenter(cfg),
        Scheme:     getConsulScheme(cfg),
        Token:      cfg.Consul.Token,
    }
}

// getConsulAddress gets the Consul address with fallback to default
func getConsulAddress(cfg *Config) string {
    return GetDefaultValue(cfg.Consul.Address, "localhost:8500")
}

// getConsulDatacenter gets the Consul datacenter with fallback to default
func getConsulDatacenter(cfg *Config) string {
    return GetDefaultValue(cfg.Consul.Datacenter, "dc1")
}

// getConsulScheme gets the Consul scheme with fallback to default
func getConsulScheme(cfg *Config) string {
    return GetDefaultValue(cfg.Consul.Scheme, "http")
}

// configureTransport sets up the HTTP transport configuration
func configureTransport(config *api.Config) {
    config.Transport = createTransportConfig()
}

// createTransportConfig creates the HTTP transport configuration
func createTransportConfig() *http.Transport {
    return &http.Transport{
        MaxIdleConns:          10,
        IdleConnTimeout:       30 * time.Second,
        DisableCompression:    false,
        TLSHandshakeTimeout:   10 * time.Second,
    }
}

// validateConsulConfig performs final validation of the configuration
func validateConsulConfig(config *api.Config) error {
    if config.Address == "" {
        return fmt.Errorf("consul address cannot be empty")
    }
    return nil
}



// createConsulClient Create the Consul client
func createConsulClient(config *api.Config) (*api.Client, error) {
    // ----------------------------
    // Configuration Validation
    // ----------------------------
    if isNilConfig(config) {
        return nil, fmt.Errorf("consul config cannot be nil - must provide valid configuration")
    }
    // ----------------------------
    // Client Initialization
    // ----------------------------
    var client *api.Client
    var initializationErr error
    client, initializationErr = api.NewClient(config)
    if hasInitializationFailed(initializationErr) {
        return nil, fmt.Errorf("consul client creation failed: %w", initializationErr)
    }
    // ----------------------------
    // Connection Verification
    // ----------------------------
    var leaderCheckErr error
    _, leaderCheckErr = client.Status().Leader()
    if hasConnectionFailed(leaderCheckErr) {
        return nil, fmt.Errorf("consul connection test failed: %w", leaderCheckErr)
    }
    // ----------------------------
    // Success Case
    // ----------------------------
    return client, nil
}

// isNilConfig checks if the provided configuration is nil
func isNilConfig(config *api.Config) bool {
    return config == nil
}

// hasInitializationFailed determines if client creation failed
func hasInitializationFailed(err error) bool {
    return err != nil
}

// hasConnectionFailed verifies if the leader check failed
func hasConnectionFailed(err error) bool {
    return err != nil
}

// Additional potential helper functions (commented out as examples)
func validateConfigContents(config *api.Config) error {
    if config.Address == "" {
        return fmt.Errorf("consul address cannot be empty")
    }
    return nil
}

func getClientTimeout(config *api.Config) time.Duration {
    if config.WaitTime > 0 {
        return config.WaitTime
    }
}
