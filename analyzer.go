package main

import (
	"fmt"
	"io"
)

type Synopsis struct {
	Summary          string
	Severity         string
	RootCause        string
	UserActionNeeded string
}

func (s Synopsis) Render(w io.Writer) {
	if s.Severity == "N/A 🟩" {
		fmt.Fprintln(w, "   Status:    Healthy 🟩")
		fmt.Fprintln(w, "   Summary:   All systems normal.")
		return
	}

	// Alignment is handled by the tabwriter in the main String function
	fmt.Fprintf(w, "   Status:    %s\n", s.Severity)
	fmt.Fprintf(w, "   Summary:   %s\n", s.Summary)
	fmt.Fprintf(w, "   Evidence:  %s\n", s.RootCause)
	fmt.Fprintf(w, "   Action:    %s\n", s.UserActionNeeded)
}

var successSynopsis Synopsis = NewSynopsis(
	"Everything looks good 🟩",
	severities["n/a"],
	"N/A",
	"N/A",
)

var severities = map[string]string{
	// Internet Connection
	"noInternetConnection": "Critical 🟥",

	// Local Reachability
	"gatewayUnreachable": "Major 🟧",
	"conflictDetected":   "Major 🟧",
	"loopbackFailure":    "Major 🟧",

	// DNS
	"totalDNSFailure":  "Critical 🟥",
	"systemDNSFailure": "Major 🟧",
	"udpDNSFailure":    "Minor 🟨",
	"dnsHijacking":     "Major 🟧",

	// Internet Reachability
	"captivePortal":     "Major 🟧",
	"captivePortalHTTP": "Critical 🟥",
	"blockedPing":       "Minor 🟨",
	"webBlocked":        "Major 🟧",

	// Performance (New)
	"criticalPerformance": "Critical 🟥", // High Packet Loss (>5%)
	"majorPerformance":    "Major 🟧",    // High Jitter or High Latency
	"minorPerformance":    "Minor 🟨",    // Low bandwidth or slight jitter

	// Firewall (For your next step)
	"criticalFirewall": "Critical 🟥", // Port 80/443 blocked
	"minorFirewall":    "Minor 🟨",    // Non-essential ports blocked (SSH/SMTP)

	"n/a": "N/A 🟩",
}

func NewSynopsis(summary string, severity string, rootCause string, userAction string) Synopsis {
	return Synopsis{summary, severity, rootCause, userAction}
}

func (d *Diagnostic) analyze() {
	report := make(map[string]Synopsis)

	// We only add to the map if the diagnostic actually ran
	report["INTERFACE"] = d.internetInterface.getSynopsis()
	if seeIfInMap(d.diagnosticsComplete, "localReachability") {
		report["LOCAL LINK"] = d.localReachability.getSynopsis()
	}
	if seeIfInMap(d.diagnosticsComplete, "dns") {
		report["DNS"] = d.dnsDiagnostic.getSynopsis()
	}
	if seeIfInMap(d.diagnosticsComplete, "internetReachability") {
		report["REACHABILITY"] = d.internetReachability.getSynopsis()
	}
	if seeIfInMap(d.diagnosticsComplete, "performance") {
		report["PERFORMANCE"] = d.performanceDiagnostic.getSynopsis()
	}
	if seeIfInMap(d.diagnosticsComplete, "firewall") {
		report["FIREWALL"] = d.firewallDiagnostic.getSynopsis()
	}

	d.synopses = report
}
