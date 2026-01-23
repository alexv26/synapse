# Synapse Diagnostic Tool 

A robust, Go-based network diagnostic utility that analyzes your connection from the physical hardware up to the application firewall. Instead of raw data, `synapse` provides a **human-readable synopsis** with actionable steps to fix connectivity issues.

## Features

* **Layered Diagnostics:** Sequential testing from local interface to global reachability.
* **Intelligent Analysis:** Detects Captive Portals (hotel/airport Wi-Fi), DNS hijacking, and UDP filtering.
* **Performance Metrics:** Measures Jitter, Latency, and Packet Loss to assess connection quality for gaming and VoIP.
* **Firewall Auditing:** Checks egress accessibility for common ports (HTTP, HTTPS, SSH, SMTP).
* **Clean CLI Output:** Uses aligned tables and status indicators for a professional terminal experience.

## Installation

```bash
git clone https://github.com/alexv26/synapse.git
cd synapse
go build -o synapse

```

## Usage

Run the diagnostic with default settings:

```bash
./synapse

```

### CLI Flags

You can customize the diagnostic behavior using the following flags:

| Flag | Description | Default |
| --- | --- | --- |
| `-bypassPerformanceDiagnostic` | Skips the speed test and latency/jitter analysis to save time. | `false` |
| `-hideDetails` | Suppresses the raw technical data (IPs, MAC addresses, raw ping counts) and only shows the **Final Diagnosis**. | `false` |

**Example: Quick Summary, Skip Performance Diagnostic**

```bash
./synapse -bypassPerformanceDiagnostic -hideDetails

```

---

## How It Works

The tool follows a **Fail-Fast** logic across seven distinct stages:

1. **Interface:** Checks if Wi-Fi/Ethernet is toggled on and has a local IP.
2. **Local Link:** Pings the Gateway (Router) to ensure local connectivity.
3. **DNS:** Verifies system and public DNS resolution and checks for interception.
4. **External Info:** Retrieves Public IP and ISP data.
5. **Reachability:** Tests for "Walled Gardens" (Captive Portals) using HTTP 204 checks.
6. **Performance:** Stress tests the link for stability (Jitter/Packet Loss).
7. **Firewall:** Probes egress ports to see if the ISP or a firewall is blocking specific services.

## Example Output

```text
[ PRIMARY INTERFACE ]
Network Interface:      Unknown ⚪️
Status:                 Not Connected 🟥 (WiFi Off/Cable Unplugged)
                        

--- FINAL DIAGNOSIS ---

INTERFACE
   Status:    Critical 🟥
   Summary:   No Connection
   Evidence:  Hardware/Interface Off
   Action:    Turn on Wi-Fi.
```

---

## Contributing

1. Fork the project.
2. Create your feature branch (`git checkout -b feature/AmazingFeature`).
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`).
4. Push to the branch (`git push origin feature/AmazingFeature`).
5. Open a Pull Request.

---
