package tunnel

import (
	"context"
	"encoding/json"
	"net/netip"
	"testing"

	"github.com/xzcode/network-core-ex/pkg/protocol"
)

func TestConnectedRoomPolicy(t *testing.T) {
	base := func() Config {
		return Config{IP: "10.160.0.1", WindowsRoomCIDR: "10.160.0.0/24", Peers: []Peer{{IP: "10.160.0.2"}}}
	}
	p, err := roomPrefix(base())
	if err != nil || p.String() != "10.160.0.0/24" {
		t.Fatalf("valid room rejected: %v %v", p, err)
	}
	for name, mutate := range map[string]func(*Config){
		"wrong subnet":     func(c *Config) { c.WindowsRoomCIDR = "10.160.1.0/24" },
		"broad route":      func(c *Config) { c.WindowsRoomCIDR = "10.160.0.0/16" },
		"peer outside":     func(c *Config) { c.Peers[0].IP = "10.160.1.2" },
		"network address":  func(c *Config) { c.IP = "10.160.0.0" },
		"broadcast peer":   func(c *Config) { c.Peers[0].IP = "10.160.0.255" },
		"physical capture": func(c *Config) { c.Peers[0].Direct = "10.160.0.99:51821" },
		"subnet export":    func(c *Config) { c.Peers[0].Subnets = []string{"192.168.2.0/24"} },
		"local export":     func(c *Config) { c.Exports = []string{"192.168.2.0/24"} },
		"discovery": func(c *Config) {
			c.Discovery.Rules = []protocol.DiscoveryRule{{Destination: "10.160.0.255", Port: 6112}}
		},
		"discovery peer": func(c *Config) { c.Peers[0].Discovery = true },
		"external":       func(c *Config) { c.External = &External{} },
		"ethernet":       func(c *Config) { c.Ethernet = true },
		"exit":           func(c *Config) { c.ManagedExit = true },
	} {
		t.Run(name, func(t *testing.T) {
			c := base()
			mutate(&c)
			if _, err := roomPrefix(c); err == nil {
				t.Fatal("unsafe room accepted")
			}
		})
	}
	c := base()
	own, _, peers, err := scopes(c)
	if err != nil || len(own) != 1 || own[0].String() != "10.160.0.1/32" || len(peers) != 1 || len(peers[0].Prefixes) != 1 || peers[0].Prefixes[0].String() != "10.160.0.2/32" {
		t.Fatalf("guard scope widened: %v %v %v", own, peers, err)
	}
	covered := ethernetExclusions(c, nil)
	if len(covered) != 1 || covered[0] != netip.MustParsePrefix("10.160.0.0/24") {
		t.Fatalf("missing underlay exclusion %v", covered)
	}
	c.ProtectHosts = []string{"10.160.0.99"}
	if err := protectUnderlay(context.Background(), c, covered); err == nil {
		t.Fatal("underlay room capture allowed")
	}
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var decoded Config
	if err = json.Unmarshal(raw, &decoded); err != nil || decoded.WindowsRoomCIDR != "" {
		t.Fatal("trusted-only route exposed to JSON")
	}
}
