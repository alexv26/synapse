package main

import (
	"fmt"
	"io"
	"strconv"
	"strings"
)

var EgressPorts = map[int]string{
	80:   "HTTP",
	443:  "HTTPS",
	53:   "DNS",
	22:   "SSH",
	25:   "SMTP",
	587:  "SMTP (Submission)",
	993:  "IMAP",
	8000: "Dev/Streaming",
	8080: "Proxy/Web",
}

type PortResult struct {
	Port    int
	Service string
	IsOpen  bool
}

func (pr PortResult) String() string {
	return strconv.Itoa(pr.Port)
}

// 3. Main struct to hold the collection of results
type EgressPortTest struct {
	Results []PortResult
}

type FirewallDiagnostic struct {
	egressPortTest EgressPortTest
}

func (fwd FirewallDiagnostic) Render(w io.Writer) {
	fmt.Fprintf(w, "Egress Port Test:\t%s\n", fwd.egressPortTest.String())

}

func NewFirewallDiagnostic(portTestServer string) FirewallDiagnostic {
	var fd FirewallDiagnostic
	fd.egressPortTest = egressPortTest(portTestServer)
	return fd
}

func (ept EgressPortTest) String() string {
	failedPorts := make([]string, 0)
	for _, result := range ept.Results {
		if !result.IsOpen {
			failedPorts = append(failedPorts, strconv.Itoa(result.Port))
		}
	}
	if len(failedPorts) > 0 {
		closedPorts := strings.Join(failedPorts, ",")
		return fmt.Sprintf("Ports %s not open 🟥", closedPorts)
	}

	return "All Ports Open 🟩"
}

func egressPortTest(portTestServer string) EgressPortTest {
	var ept EgressPortTest
	res := make([]PortResult, 0)
	for port, service := range EgressPorts {
		pr := PortResult{port, service, testTCPHandshake(portTestServer, port)}
		res = append(res, pr)
	}
	ept.Results = res
	return ept

}

func (d *Diagnostic) runFirewallDiagnostic(portTestServer string) {
	d.firewallDiagnostic = NewFirewallDiagnostic(portTestServer)
	d.diagnosticsComplete["firewall"] = true
}

func (fd FirewallDiagnostic) getSynopsis() Synopsis {
	var criticalBlocked []string
	var minorBlocked []string

	// Categorize failures
	for _, res := range fd.egressPortTest.Results {
		if !res.IsOpen {
			// Ports 80 and 443 are essential for almost all web traffic
			if res.Port == 80 || res.Port == 443 {
				criticalBlocked = append(criticalBlocked, res.Service)
			} else {
				minorBlocked = append(minorBlocked, fmt.Sprintf("%s (%d)", res.Service, res.Port))
			}
		}
	}

	// 1. CRITICAL: Web Traffic is blocked
	if len(criticalBlocked) > 0 {
		return NewSynopsis(
			"Critical Firewall Blockade 🟥",
			severities["criticalFirewall"],
			fmt.Sprintf("Essential web ports are blocked: %s.", strings.Join(criticalBlocked, ", ")),
			"Your network is preventing standard web browsing. Check for a restrictive corporate firewall or 'Parental Control' software.",
		)
	}

	// 2. MINOR: Specific services are blocked
	if len(minorBlocked) > 0 {
		return NewSynopsis(
			"Service-Specific Firewall Block 🟨",
			severities["minorFirewall"],
			fmt.Sprintf("The following services are restricted: %s.", strings.Join(minorBlocked, ", ")),
			"Most web browsing will work, but specific apps (like Email clients or SSH) may fail on this network.",
		)
	}

	// 3. SUCCESS
	return successSynopsis
}
