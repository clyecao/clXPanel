package xray

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/mhsanaei/3x-ui/v3/internal/util/json_util"
	"github.com/mhsanaei/3x-ui/v3/internal/util/version"
)

// InboundConfig represents an Xray inbound configuration.
// It defines how Xray accepts incoming connections including protocol, port, and settings.
type InboundConfig struct {
	// TuicRelay owns client revocation outside Xray; its user edits must not restart the core.
	TuicRelay      bool                 `json:"-"`
	TuicInboundID  int                  `json:"-"`
	Listen         json_util.RawMessage `json:"listen"` // listen cannot be an empty string
	Port           int                  `json:"port"`
	Protocol       string               `json:"protocol"`
	Settings       json_util.RawMessage `json:"settings"`
	StreamSettings json_util.RawMessage `json:"streamSettings,omitempty"`
	Tag            string               `json:"tag"`
	Sniffing       json_util.RawMessage `json:"sniffing,omitempty"`
}

// WithDefaultRealityMinVersion fills an unset server-side REALITY version floor.
// A configured upper bound below the default keeps its existing range.
func WithDefaultRealityMinVersion(raw string) string {
	const minimum = "1.8.2"
	var stream map[string]any
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&stream); err != nil || strings.TrimSpace(raw[decoder.InputOffset():]) != "" {
		return raw
	}
	security, _ := stream["security"].(string)
	reality, _ := stream["realitySettings"].(map[string]any)
	if !strings.EqualFold(security, "reality") || reality == nil {
		return raw
	}
	if min := reality["minClientVer"]; min != nil && min != "" {
		return raw
	}
	if max, _ := reality["maxClientVer"].(string); max != "" {
		// Xray treats "1" and "1.8" as "1.0.0" and "1.8.0".
		parts := strings.Split(max, ".")
		for len(parts) < 3 {
			parts = append(parts, "0")
		}
		if cmp, ok := version.Compare(strings.Join(parts, "."), minimum); !ok || cmp < 0 {
			return raw
		}
	}
	reality["minClientVer"] = minimum
	out, err := json.Marshal(stream)
	if err != nil {
		return raw
	}
	return string(out)
}

// Equals compares two InboundConfig instances for deep equality.
func (c *InboundConfig) Equals(other *InboundConfig) bool {
	if !bytes.Equal(c.Listen, other.Listen) {
		return false
	}
	if c.Port != other.Port {
		return false
	}
	if c.Protocol != other.Protocol {
		return false
	}
	if !bytes.Equal(c.Settings, other.Settings) {
		return false
	}
	if !bytes.Equal(c.StreamSettings, other.StreamSettings) {
		return false
	}
	if c.Tag != other.Tag {
		return false
	}
	if !bytes.Equal(c.Sniffing, other.Sniffing) {
		return false
	}
	return true
}
