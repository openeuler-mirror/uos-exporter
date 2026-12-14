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
