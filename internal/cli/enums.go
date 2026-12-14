package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/sporttrax-inc/sporttrax-cli/internal/api"
)

// boolValues is flag vocabulary rather than a server enum: the API filters
// booleans on 1/0, but a flag reads better as true/false, so commands
// accept these and map them on the way out (see boolFilter).
var boolValues = []string{"true", "false"}

// parseIDList validates a list of positive numeric IDs (from repeated or
// comma-separated flags) and returns their normalized decimal strings.
func parseIDList(flag string, values []string) ([]string, error) {
	if len(values) == 0 {
		return nil, fmt.Errorf("invalid --%s: at least one positive number is required", flag)
	}
	if len(values) > api.MaxFilterIDs {
		return nil, fmt.Errorf("invalid --%s: accepts at most %d IDs (got %d)", flag, api.MaxFilterIDs, len(values))
	}
	out := make([]string, 0, len(values))
	for _, raw := range values {
		trimmed := strings.TrimSpace(raw)
		id, err := strconv.ParseInt(trimmed, 10, 64)
		if err != nil || id < 1 {
			return nil, fmt.Errorf("invalid --%s %q: must be a positive number", flag, raw)
		}
		out = append(out, strconv.FormatInt(id, 10))
	}
	return out, nil
}

// validateEnumList validates every value in a repeated/comma-separated enum
// flag before any API request is made.
func validateEnumList(flag string, values, allowed []string) ([]string, error) {
	if len(values) == 0 {
		return nil, fmt.Errorf("invalid --%s: must be one of %s", flag, strings.Join(allowed, ", "))
	}
	out := make([]string, 0, len(values))
	for _, raw := range values {
		v := strings.TrimSpace(raw)
		if err := validateEnum(flag, v, allowed); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

func boolPtr(b *bool) string {
	if b == nil {
		return ""
	}
	return strconv.FormatBool(*b)
}

func markDisplayWithUnits(m api.ResultMark, units string) string {
	display := m.Display
	switch units {
	case "english":
		if e := strPtr(m.English); e != "" {
			display = e
		}
	case "metric":
		if met := strPtr(m.Metric); met != "" {
			display = met
		}
	}
	return display
}
