package startup

import (
	"os"
	"strings"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/envfile"
	"wingmans/chopstick/internal/platform/outbound"
)

// Environment belongs to one invocation. Only cmd packages resolve settings.
type Environment struct {
	file map[string]string
}

// Do not render the contents of a project environment file in diagnostics.
func (Environment) String() string       { return "startup settings (redacted)" }
func (env Environment) GoString() string { return env.String() }

// Load reads project settings without changing the process environment.
func Load(path string) (Environment, error) {
	file, err := envfile.Read(path)

	return Environment{file: file}, err
}

// Lookup distinguishes explicit empty settings from omitted ones.
func (env Environment) Lookup(key string) (string, bool) {
	value, ok := os.LookupEnv(key)
	if !ok {
		value, ok = env.file[key]
	}

	return strings.TrimSpace(value), ok
}

func (env Environment) Value(key, fallback string) string {
	if value, ok := env.Lookup(key); ok {
		return value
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
