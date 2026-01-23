package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"time"
)

var testNames = map[string]string{
	"system": "System DNS Test",
	"public": "Public DNS Test",
	"udp":    "UDP DNS Test",
	"tcp":    "TCP DNS Test",
}

var DNSTESTHOST string = "www.google.com"

type DNSTestResults struct {
	testName string
	passed   bool
	ips      []net.IP
	duration time.Duration
}

func (r DNSTestResults) String() string {
	status := "Success 🟩"
	if !r.passed {
		status = "Failure 🟥"
	}

	return fmt.Sprintf("%s | %s | %s", status, r.duration.Round(time.Millisecond), r.ips)
}

type DNSDiagnostic struct {
	systemDNSTest DNSTestResults
	publicDNSTest DNSTestResults
	udpDNS        DNSTestResults
	tcpDNS        DNSTestResults
	hijacking     bool
	pass          bool
}

func (diag DNSDiagnostic) Render(w io.Writer) {
	fmt.Fprintf(w, "System DNS:\t%s\n", diag.systemDNSTest)
	fmt.Fprintf(w, "Public DNS:\t%s\n", diag.publicDNSTest)
	fmt.Fprintf(w, "DNS Using UDP:\t%s\n", diag.udpDNS)
	fmt.Fprintf(w, "DNS Using TCP:\t%s\n", diag.tcpDNS)
	hijacking := "None Detected 🟩"
	if diag.hijacking {
		hijacking = "Detected 🟥"
	}
	fmt.Fprintf(w, "Hijacking:\t%v\n", hijacking)
}

func dnsLookup(r *net.Resolver, host string) ([]net.IP, time.Duration, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*2)
	defer cancel()

	start := time.Now()
	ips, lookupErr := r.LookupIP(ctx, "ip4", host)
	duration := time.Since(start)

	if lookupErr != nil {
		return nil, duration, lookupErr
	}

	return ips, duration, nil
}

func testDNS(mode string, host string) DNSTestResults {
	var results DNSTestResults
	results.testName = testNames[mode]
	var r *net.Resolver
	switch mode {
	case "system":
		r = &net.Resolver{
			PreferGo: true,
		}
	case "public":
		r = &net.Resolver{
			PreferGo: true,
			Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
				d := net.Dialer{
					Timeout: time.Second * 5,
				}
				return d.DialContext(ctx, network, "8.8.8.8:53")
			},
		}
	case "tcp":
		r = &net.Resolver{
			PreferGo: true,
			Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
				d := net.Dialer{}
				// You can ignore the 'network' variable passed by the OS
				// and force "tcp" or "udp" here.
				return d.DialContext(ctx, "tcp", address)
			},
		}
	default:
		r = &net.Resolver{
			PreferGo: true,
			Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
				d := net.Dialer{}
				// You can ignore the 'network' variable passed by the OS
				// and force "tcp" or "udp" here.
				return d.DialContext(ctx, "udp", address)
			},
		}
	}

	ips, duration, lookupErr := dnsLookup(r, host)
	if lookupErr != nil {
		results.passed = false
		return results
	}
	results.ips = ips
	results.duration = duration
	results.passed = true
	return results

}

func NewDNSDiagnostic() (DNSDiagnostic, error) {
	var dnsdiag DNSDiagnostic
	dnsdiag.pass = true

	// 1. Test system DNS
	systemTestResults := testDNS("system", DNSTESTHOST)
	if !systemTestResults.passed {
		dnsdiag.pass = false
	}
	dnsdiag.systemDNSTest = systemTestResults

	// 2. Test Google's public DNS
	publicTestResults := testDNS("public", DNSTESTHOST)
	if !publicTestResults.passed {
		dnsdiag.pass = false
	}
	dnsdiag.publicDNSTest = publicTestResults

	// 3. Check for UDP and TCP capabilities
	udpTestResults := testDNS("udp", DNSTESTHOST)
	if !udpTestResults.passed {
		dnsdiag.pass = false
	}
	dnsdiag.udpDNS = udpTestResults
	tcpTestResults := testDNS("tcp", DNSTESTHOST)
	if !tcpTestResults.passed {
		dnsdiag.pass = false
	}
	dnsdiag.tcpDNS = tcpTestResults

	// 4. Hijack Detection
	hijackTestResults := testDNS("system", "this-domain-should-not-exist.invalid")
	if !hijackTestResults.passed {
		dnsdiag.hijacking = false
	} else {
		dnsdiag.hijacking = true
	}

	return dnsdiag, nil

}

func (d *Diagnostic) runDNSDiagnostic() error {
	dnsDiag, dnsErr := NewDNSDiagnostic()
	if dnsErr != nil {
		return dnsErr
	}

	d.dnsDiagnostic = dnsDiag
	d.diagnosticsComplete["dns"] = true
	return nil
}

func (dnsdiag DNSDiagnostic) getSynopsis() Synopsis {
	if !dnsdiag.pass {
		if !dnsdiag.systemDNSTest.passed && dnsdiag.publicDNSTest.passed {
			return NewSynopsis(
				"System DNS failure.",
				severities["systemDNSFailure"],
				"Your computer's assigned DNS server is not responding, but the internet is reachable.",
				"Your ISP's DNS might be down. Manually set your DNS to 8.8.8.8 or 1.1.1.1 in System Settings to restore browsing.",
			)
		} else if !dnsdiag.systemDNSTest.passed && !dnsdiag.publicDNSTest.passed {
			return NewSynopsis(
				"Complete DNS Failure 🟥",
				severities["totalDNSFailure"],
				"No DNS servers are reachable over any protocol.",
				"While your 'Internet Reachability' (Ping) might pass, you cannot browse by name. This usually indicates a deep ISP routing issue or a very restrictive corporate firewall.",
			)
		} else if !dnsdiag.udpDNS.passed && dnsdiag.tcpDNS.passed {
			return NewSynopsis(
				"DNS Traffic Restricted 🟨",
				severities["udpDNSFailure"],
				"Standard DNS queries (UDP) are being blocked or dropped, but secure/fallback queries (TCP) work.",
				"A firewall or security software is over-filtering your traffic. Check 'Stealth Mode' or Firewall settings.",
			)
		}
	}

	if dnsdiag.hijacking {
		return NewSynopsis(
			"DNS Interception Detected 🟧",
			severities["dnsHijacking"],
			"Your DNS queries are being intercepted and redirected by a third party (ISP, Firewall, or Malware).",
			"You are on a managed network or using a 'Filtered' ISP. If you are at home, scan for unauthorized network glass/proxies.",
		)
	}

	return successSynopsis
}
