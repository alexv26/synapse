package main

import (
	"bytes"
	"errors"
	"fmt"
	"net"
	"text/tabwriter"
)

type Diagnostic struct {
	diagnosticsComplete   map[string]bool
	flags                 DFlags
	connectedInterfaces   []Interface
	mainIP                net.IP
	internetInterface     Interface
	gatewayInfo           GatewayInfo
	externalNetworkInfo   ExternalNetworkInfo
	localReachability     LocalReachabilityInfo
	dnsDiagnostic         DNSDiagnostic
	internetReachability  InternetReachabilityDiagnostic
	performanceDiagnostic PerformanceDiagnostic
	firewallDiagnostic    FirewallDiagnostic
	synopses              map[string]Synopsis
}

var diagnostics = map[string]bool{
	"interface":            false,
	"localReachability":    false,
	"dns":                  false,
	"externalNetworkInfo":  false,
	"internetReachability": false,
	"performance":          false,
	"firewall":             false,
}

func (d Diagnostic) String() string {
	var buf bytes.Buffer
	w := tabwriter.NewWriter(&buf, 24, 1, 2, ' ', 0)

	if d.flags.showDetails {
		// 1. Always show Primary Interface (it's the first step)
		fmt.Fprintln(w, "\n[ PRIMARY INTERFACE ]")
		d.internetInterface.Render(w)

		// 2. Gateway & Local Reachability (Run in step 2)
		if seeIfInMap(d.diagnosticsComplete, "localReachability") {
			fmt.Fprintln(w, "\n[ GATEWAY ROUTER INFO ]")
			d.gatewayInfo.Render(w)
			fmt.Fprintln(w, "\n[ LOCAL NETWORK REACHABILITY ]")
			d.localReachability.Render(w)
		}

		// 3. DNS
		if seeIfInMap(d.diagnosticsComplete, "dns") {
			fmt.Fprintln(w, "\n[ DNS LOGIC & RESOLUTION ]")
			d.dnsDiagnostic.Render(w)
		}

		// 4. External Network Info
		if seeIfInMap(d.diagnosticsComplete, "externalNetworkInfo") {
			fmt.Fprintln(w, "\n[ EXTERNAL NETWORK INFO ]")
			d.externalNetworkInfo.Render(w)
		}

		// 5. Internet Reachability
		if seeIfInMap(d.diagnosticsComplete, "internetReachability") {
			fmt.Fprintln(w, "\n[ INTERNET REACHABILITY ]")
			d.internetReachability.Render(w)
		}

		// 6. Performance
		if seeIfInMap(d.diagnosticsComplete, "performance") {
			fmt.Fprintln(w, "\n[ PERFORMANCE ]")
			d.performanceDiagnostic.Render(w)
		}

		// 7. Firewall (Your final step)
		if seeIfInMap(d.diagnosticsComplete, "firewall") {
			fmt.Fprintln(w, "\n[ FIREWALL ]")
			d.firewallDiagnostic.Render(w)
		}
	}

	fmt.Fprintln(w, "\n--- FINAL DIAGNOSIS ---")

	order := []string{"INTERFACE", "LOCAL LINK", "DNS", "REACHABILITY", "PERFORMANCE", "FIREWALL"}

	for _, name := range order {
		if report, exists := d.synopses[name]; exists {
			// Print the Protocol Name in a clean header
			fmt.Fprintf(w, "\n%s\n", name)

			// Render the synopsis with the internal indentation
			report.Render(w)
		}
	}

	fmt.Fprintln(w, "\n-----------------------")

	w.Flush()
	return buf.String()
}

func run_diagnostic(flgs DFlags) (Diagnostic, error) {
	var d Diagnostic
	d.flags = flgs
	d.diagnosticsComplete = diagnostics
	// 1. Interface and link status
	// Goal: Is networking even turned on and connected?
	// Goal: Does the device have a valid local network identity?
	d.runInterfaceDiagnostic()
	if !d.internetInterface.Status.running {
		return d, errors.New("no Internet connection detected.")
	}

	// 2: Local Network Reachability
	// Goal: Can the device talk to nearby devices?
	lriDiagErr := d.runLocalReachabilityDiagnostic()
	if lriDiagErr != nil {
		return d, lriDiagErr
	}

	if !d.localReachability.pass {
		return d, nil
	}

	// 3: DNS Configuration and Resolution
	// Goal: Can names be translated into IPs?
	dnsDiagErr := d.runDNSDiagnostic()
	if dnsDiagErr != nil {
		return d, dnsDiagErr
	}

	if !d.dnsDiagnostic.pass {
		return d, nil
	}

	// 4: External Network Info
	eniErr := d.getExternalNetworkInfo()
	if eniErr != nil {
		return d, eniErr
	}

	// 5: External Connectivity (Internet Reachability)
	// Goal: Can packets leave the local network?
	irErr := d.runInternetReachabilityDiagnostic()
	if irErr != nil {
		return d, irErr
	}

	if !d.internetReachability.pass {
		return d, nil
	}

	// 6: Latency & Packet Quality
	// Goal: How reliable is the connection?
	if flgs.doPerformanceDiagnostic {
		pdErr := d.runPerformanceDiagnostic(20, "1.1.1.1") // 1.1.1.1 = cloudflare
		if pdErr != nil {
			return d, pdErr
		}
	}

	// 7: Firewall / Port Accessibility
	// Goal: Is traffic being blocked?
	d.runFirewallDiagnostic("portquiz.net")


	return d, nil
}

// TODO: Better error handling and messages
