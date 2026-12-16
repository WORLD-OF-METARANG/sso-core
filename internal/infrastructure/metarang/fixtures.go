package metarang

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

type Registry interface {
	LookupRegistration(context.Context, string) (bool, string, error)
}

type Fixture struct {
	Registered bool   `json:"already_registered"`
	Code       string `json:"user_code"`
}

type fixtureRegistry map[string]Fixture

// Local fixtures emulate only the external membership lookup. Wallet signatures,
// nonces, ownership and all database writes still use the normal application.
func LoadRegistry(baseURL, fixturePath, environment string) (Registry, error) {
	if fixturePath == "" {
		return Client{BaseURL: baseURL}, nil
	}
	if environment != "development" {
		return nil, errors.New("local wallet fixtures require development mode")
	}
	resolved, err := filepath.Abs(fixturePath)
	if err != nil {
		return nil, errors.New("local wallet fixtures are unavailable")
	}
	for _, part := range strings.Split(filepath.Clean(fixturePath), string(filepath.Separator)) {
		if part == ".." {
			return nil, errors.New("local wallet fixture path may not traverse parent directories")
		}
	}
	data, err := os.ReadFile(resolved) // #nosec G304 -- resolved path is constrained to the working directory above.
	if err != nil || len(data) > 256*1024 {
		return nil, errors.New("local wallet fixtures are unavailable")
	}
	var entries fixtureRegistry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, errors.New("invalid local wallet fixtures")
	}
	for address, entry := range entries {
		if len(address) != 42 || !strings.HasPrefix(address, "0x") || (entry.Registered && entry.Code == "") {
			return nil, errors.New("invalid local wallet fixture entry")
		}
	}
	return entries, nil
}

func (f fixtureRegistry) LookupRegistration(_ context.Context, address string) (bool, string, error) {
	entry := f[strings.ToLower(address)]
	return entry.Registered, entry.Code, nil
}
