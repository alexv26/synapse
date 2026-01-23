package main

import (
	"fmt"
	"io"
	"net"
	"strings"
	"time"

	"github.com/jackpal/gateway"
	"github.com/mostlygeek/arp"
)

type LocalReachabilityInfo struct {
	loopbackTest         bool
	gatewayCommunication bool
	ARPInspection        bool
	conflictDetection    bool
	pass                 bool
}

func (lri LocalReachabilityInfo) Render(w io.Writer) {
	// Helper to pick emoji
	status := func(b bool) string {
		if b {
			return "Pass 🟩"
		}
		return "Fail 🟥"
	}

	// Note: for Conflict Detection, 'true' means it passed (no conflict)
	fmt.Fprintf(w, "Loopback Test:\t%s\n", status(lri.loopbackTest))
	fmt.Fprintf(w, "Gateway Communication:\t%s\n", status(lri.gatewayCommunication))
	fmt.Fprintf(w, "ARP Inspection:\t%s\n", status(lri.ARPInspection))
	fmt.Fprintf(w, "IP Conflict Detection:\t%s\n", status(lri.conflictDetection))

}

func (g GatewayInfo) Render(w io.Writer) {

	macStr := "Unknown ⚪️"
	gatewayIPStr := g.gatewayIP.String()
	if g.gatewayIP == nil {
		gatewayIPStr = "Unknown ⚪️"
	}
	if g.gatewayMAC != nil {
		macStr = g.gatewayMAC.String()
	}

	fmt.Fprintf(w, "Gateway IP:\t%s\n", gatewayIPStr)
	fmt.Fprintf(w, "Gateway MAC:\t%s\n", macStr)
}

type GatewayInfo struct {
	gatewayIP  net.IP
	gatewayMAC net.HardwareAddr
}

// TODO: Does not work when wifi is off
func (lri *LocalReachabilityInfo) lbTest() {
	listener, listenerErr := net.Listen("tcp", "localhost:0")
	if listenerErr != nil {
		lri.loopbackTest = false
		lri.pass = false
		return
	}
	defer listener.Close()

	addr := listener.Addr().String()
	conn, connErr := net.DialTimeout("tcp", addr, 500*time.Millisecond)
	if connErr != nil {
		lri.loopbackTest = false
		lri.pass = false
	}
	defer conn.Close()

	lri.loopbackTest = true
}

func (lri *LocalReachabilityInfo) gatewayCommunicationTest(gatewayIP net.IP) {
	target := net.JoinHostPort(gatewayIP.String(), "80")
	conn, connErr := net.DialTimeout("tcp", target, time.Second*2)
	if connErr != nil {
		// IMPORTANT: In networking, "Connection Refused" means success!
		// It means the packet reached the gateway and the gateway said "I'm here, but port 80 is closed."
		if strings.Contains(connErr.Error(), "connect: connection refused") {
			lri.gatewayCommunication = true
			return
		}
		// If it's a "i/o timeout" or "no route to host", the gateway is unreachable.
		lri.gatewayCommunication = false
		lri.pass = false
		return
	}
	defer conn.Close()
	lri.gatewayCommunication = true

}

// Gemini generated
func fixAndParseMAC(macStr string) (net.HardwareAddr, error) {
	parts := strings.Split(macStr, ":")
	for i, part := range parts {
		if len(part) == 1 {
			// Pad single digits with a leading zero: "1" -> "01"
			parts[i] = "0" + part
		}
	}

	paddedMac := strings.Join(parts, ":")
	return net.ParseMAC(paddedMac)
}

// ARP lookup
func arpLookup(targetIP string) (bool, net.HardwareAddr, error) {
	mac := arp.Search(targetIP)
	if mac == "" || mac == "(incomplete)" {
		return false, nil, nil
	}
	hwa, err := fixAndParseMAC(mac)
	if err != nil {
		return false, nil, err
	}

	return true, hwa, nil

}

func NewLocalReachabilityInfo(internetInterface Interface) (LocalReachabilityInfo, GatewayInfo, error) {
	var lri LocalReachabilityInfo
	lri.pass = true
	var gwi GatewayInfo
	// 1. Run Loopback Test
	lri.lbTest()

	// 2. Check gateway communication
	gatewayIP, getGatewayIPErr := gateway.DiscoverGateway()
	if getGatewayIPErr != nil {
		return lri, gwi, getGatewayIPErr
	}
	gwi.gatewayIP = gatewayIP
	lri.gatewayCommunicationTest(gatewayIP)

	// 3. Check if gateway is in ARP.
	// NOTE: If gateway comm fails but gateway is in ARP, there is likely firewall problems
	gatewayInArp, mac, arpErr := arpLookup(gatewayIP.String())
	if arpErr != nil {
		return lri, gwi, arpErr
	}
	lri.ARPInspection = gatewayInArp
	if !gatewayInArp {
		lri.pass = false
	}
	gwi.gatewayMAC = mac

	// 4. Check for a duplicate IP in ARP table
	clientInArp, clientMacInArp, arpErr := arpLookup(internetInterface.IPv4[0].String()) // TODO: Make sure im getting the right IP
	if !clientInArp {
		lri.conflictDetection = true
	} else {
		// If we ARE in the table, the MACs MUST match
		if internetInterface.HardwareAddr.String() == clientMacInArp.String() {
			lri.conflictDetection = true
		} else {
			lri.conflictDetection = false // CONFLICT!
			lri.pass = false
		}
	}

	return lri, gwi, nil
}

func (d *Diagnostic) runLocalReachabilityDiagnostic() error {
	lri, gatewayInfo, lriErr := NewLocalReachabilityInfo(d.internetInterface)
	if lriErr != nil {
		return lriErr
	}
	d.localReachability = lri
	d.gatewayInfo = gatewayInfo
	d.diagnosticsComplete["localReachability"] = true

	return nil
}

func (lri LocalReachabilityInfo) getSynopsis() Synopsis {
	// 2. Local reachability
	if !lri.pass {
		// Priority 1: Software stack failure
		if !lri.loopbackTest {
			return NewSynopsis(
				"Internal Network Error 🟥",
				severities["loopbackFailure"],
				"Loopback test failed",
				"Restart your computer's networking stack or reboot.",
			)
		}
		// Priority 2: Physical/Link failure to router
		if !lri.gatewayCommunication {
			return NewSynopsis(
				"Gateway Unreachable 🟥",
				severities["gatewayUnreachable"],
				"Cannot ping default gateway",
				"Check your connection to the router/access point.",
			)
		}
		// Priority 3: Network environment issues
		if !lri.conflictDetection {
			return NewSynopsis(
				"IP Address Conflict 🟨",
				severities["conflictDetected"],
				"Another device is using your IP address",
				"Try disconnecting and reconnecting to Wi-Fi to renew your IP.",
			)
		}
	}
	return successSynopsis

}
