package main

import (
	"fmt"
	"io"
	"net/http"
	"time"

	probing "github.com/prometheus-community/pro-bing"
)

var DEFAULT_PING_SIZE int = 24

type InternetReachabilityDiagnostic struct {
	pingTest             bool
	captivePortalTest    bool
	captivePortalFailure string
	pass                 bool
}

func (ird InternetReachabilityDiagnostic) Render(w io.Writer) {
	status := func(b bool) string {
		if b {
			return "Pass 🟩"
		}
		return "Fail 🟥"
	}
	fmt.Fprintf(w, "Ping Test:\t%s\n", status(ird.pingTest))
	fmt.Fprintf(w, "Captive Portal Test:\t%s\n", status(ird.captivePortalTest))
}

func ping(pinger *probing.Pinger) (probing.Statistics, error) {

	err := pinger.Run()
	if err != nil {
		return probing.Statistics{}, err
	}

	return *pinger.Statistics(), nil
}

func (ird *InternetReachabilityDiagnostic) pt(target string) {
	pinger, err := probing.NewPinger(target)
	pinger.Timeout = time.Second * 2
	if err != nil {
		ird.pingTest = false
		ird.pass = false
		return
	}
	pingStats, pingErr := ping(pinger)
	if pingErr != nil {

		ird.pingTest = false
		ird.pass = false
		return
	}

	if pingStats.PacketsRecv > 0 {
		ird.pingTest = true

	} else {
		ird.pingTest = false
		ird.pass = false
	}
}

func (ird *InternetReachabilityDiagnostic) cpt(targetUrl string) {
	// http://www.gstatic.com/generate_204
	resp, httpErr := http.Get(targetUrl)
	if httpErr != nil {
		ird.captivePortalTest = false
		ird.pass = false
		ird.captivePortalFailure = "httpErr"
		return
	}

	if resp.StatusCode != 204 {
		ird.captivePortalTest = false
		ird.pass = false
		ird.captivePortalFailure = "not204"
		return
	}
	ird.captivePortalTest = true
}

func NewInternetReachabilityDiagnostic(pingTestIP string, cptUrl string) InternetReachabilityDiagnostic {
	var ird InternetReachabilityDiagnostic
	ird.pass = true
	ird.pt(pingTestIP)
	ird.cpt(cptUrl)
	return ird
}

func (d *Diagnostic) runInternetReachabilityDiagnostic() error {
	ird := NewInternetReachabilityDiagnostic("1.1.1.1", "http://www.gstatic.com/generate_204")
	d.internetReachability = ird
	d.diagnosticsComplete["internetReachability"] = true
	return nil
}

/*
type InternetReachabilityDiagnostic struct {
	pingTest          bool
	captivePortalTest bool
	pass              bool
}
*/

func (ird InternetReachabilityDiagnostic) getSynopsis() Synopsis {
	if !ird.pass {
		if !ird.pingTest && !ird.captivePortalTest && ird.captivePortalFailure == "not204" {
			return NewSynopsis(
				"Captive Portal Detected 🟨",
				severities["captivePortal"],
				"The network is intercepting your request. Instead of the expected '204 No Content,' the gateway returned a login page or redirect.",
				"Open your browser and navigate to any website to complete the network's sign-in process.",
			)
		}
		if !ird.pingTest && !ird.captivePortalTest && ird.captivePortalFailure == "httpErr" {
			return NewSynopsis(
				"Internet Unreachable 🟥",
				severities["captivePortalHTTP"],
				"Both low-level (Ping) and high-level (HTTP) requests failed to leave the local network.",
				"Your router is not providing an internet route. Check your modem's WAN/Internet light or contact your ISP.",
			)
		}
		if ird.pingTest && !ird.captivePortalTest {
			return NewSynopsis(
				"Web Traffic Blocked 🟧",
				severities["webBlocked"],
				"Low-level connectivity is working, but HTTP requests are being blocked or modified. This often happens with misconfigured VPNs or parental control filters.",
				"Disable any active VPNs or Proxies and try again.",
			)
		}

	}

	if !ird.pingTest && ird.captivePortalTest {
		return NewSynopsis(
			"ICMP Restricted 🟨",
			severities["pingBlocked"],
			"You have full web access (204 received), but the network is configured to block Ping (ICMP) packets.",
			"No action needed. This is a common security configuration on public or corporate Wi-Fi.",
		)
	}

	return successSynopsis
}
