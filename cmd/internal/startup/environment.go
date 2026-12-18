package startup

import (
	"fmt"
	"io"
	"os"
	"strings"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/envfile"
	"wingmans/chopstick/internal/platform/outbound"
)

// Environment belongs to one invocation. Only cmd packages resolve settings.
type Environment struct {
	file     map[string]string
	warnings io.Writer
	warned   map[string]bool
}

// Do not render the contents of a project environment file in diagnostics.
func (Environment) String() string       { return "startup settings (redacted)" }
func (env Environment) GoString() string { return env.String() }

// Load reads the optional project settings. Gateway credentials are read
// separately only when a command needs external HTTP.
func Load(path string, warnings io.Writer) (Environment, error) {
	file, err := envfile.Read(path)

	return Environment{file: file, warnings: warnings, warned: make(map[string]bool)}, err
}

func aliases(key string) []string {
	switch key {
	case "CHOP_DATA_DIR":
		return []string{"CHOPSTICK_DATA_DIR"}
	case "CHOP_LOG_LEVEL":
		return []string{"LOG_LEVEL", "LOGLEVEL"}
	case "CHOP_NATS_URL":
		return []string{"EDGAR_NATS_URL"}
	case "CHOP_INGEST_COMMAND_ADDRESS":
		return []string{"CHOP_COMMAND_ADDRESS"}
	case "CHOP_WEB_ADDRESS":
		return []string{"EDGAR_HTTP_ADDRESS", "EDGAR_FILINGS_ADDRESS", "EDGAR_NEWS_ADDRESS"}
	case "CHOP_EDGAR_SET", "CHOP_EDGAR_FROM_YEAR", "CHOP_EDGAR_FORM_TYPES":
		return []string{strings.TrimPrefix(key, "CHOP_")}
	case "CHOP_SEC_USER_AGENT", "CHOP_SEC_BASE_URL":
		return []string{"EDGAR_" + strings.TrimPrefix(key, "CHOP_SEC_")}
	case "CHOP_FOREX_CURRENCY", "CHOP_FOREX_CURRENCY_DENOM", "CHOP_FOREX_START_PERIOD", "CHOP_FOREX_END_PERIOD", "CHOP_FOREX_OUTPUT":
		return []string{"ECB_" + strings.TrimPrefix(key, "CHOP_FOREX_")}
	}

	return nil
}

// Value gives the process priority over the project file. Within a source
// the canonical name wins, followed by non-empty legacy names in order.
func (env Environment) Value(key, fallback string) string {
	names := append([]string{key}, aliases(key)...)
	for _, lookup := range []func(string) (string, bool){os.LookupEnv, env.fileValue} {
		for _, name := range names {
			value, ok := lookup(name)
			if !ok {
				continue
			}

			value = strings.TrimSpace(value)
			if name != key {
				if value == "" && key != "CHOP_EDGAR_SET" {
					continue
				}

				if env.warnings != nil && !env.warned[name] {
					fmt.Fprintf(env.warnings, "warning: %s is deprecated, use %s\n", name, key)
					env.warned[name] = true
				}
			}

			return value
		}
	}

	return fallback
}

func (env Environment) DataDir() appdata.Dir {
	return appdata.Dir(env.Value(appdata.EnvName, appdata.DefaultRoot))
}

// Gateway reads only the three gateway keys from the generated file.
func (env Environment) Gateway(dir appdata.Dir) (outbound.Config, error) {
	file, err := envfile.Read(dir.Path("run", "outbound-gateway.env"))
	if err != nil {
		return outbound.Config{}, err
	}

	cfg := outbound.Config{
		GatewayURL: env.Value(outbound.GatewayURLEnv, file[outbound.GatewayURLEnv]),
		Username:   env.Value(outbound.GatewayUserEnv, file[outbound.GatewayUserEnv]),
		Password:   env.Value(outbound.GatewayPassEnv, file[outbound.GatewayPassEnv]),
	}

	return cfg, cfg.Validate()
}

func (env Environment) fileValue(key string) (string, bool) {
	value, ok := env.file[key]

	return value, ok
}
