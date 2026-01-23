package main

import (
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"

	probing "github.com/prometheus-community/pro-bing"
)

type PerformanceDiagnostic struct {
	ping          time.Duration
	pingServer    string
	numPings      int
	jitter        time.Duration
	packetLoss    float64
	downloadSpeed float64
}

func (p PerformanceDiagnostic) Render(w io.Writer) {
	fmt.Fprintf(w, "Sent %d pings to %s\n", p.numPings, p.pingServer)
	fmt.Fprintf(w, "Ping:\t%v\n", p.ping)
	fmt.Fprintf(w, "Packet Loss:\t%v%s\n", p.packetLoss*100, "%")
	fmt.Fprintf(w, "Jitter:\t%v\n", p.jitter)
	fmt.Fprintf(w, "Download Speed:\t%.2f Mbps\n", p.downloadSpeed)
}

func getAvgRTT(pingServer string, numPings int) (time.Duration, float64, time.Duration, error) {
	pinger, err := probing.NewPinger(pingServer)
	if err != nil {
		return 0, 1, 0, err
	}

	pinger.Count = numPings
	pinger.Timeout = time.Second * 5
	pinger.Timeout = 70 * time.Second

	var packetsRecieved int
	var totalRTT time.Duration
	var totalJitter time.Duration
	var prevRTT time.Duration

	pinger.OnRecv = func(pkt *probing.Packet) {
		totalRTT += pkt.Rtt
		packetsRecieved++

		if packetsRecieved > 1 {
			totalJitter += time.Duration(math.Abs(float64(pkt.Rtt - prevRTT)))
		}
		prevRTT = pkt.Rtt

	}

	pingErr := pinger.Run()
	if pingErr != nil {
		return 0, 1, 0, pingErr
	}

	if packetsRecieved == 0 {
		return 0, 1, 0, errors.New("no packets recieved")
	}

	// Correct way to get a decimal (e.g., 0.8333)
	loss := float64(numPings-packetsRecieved) / float64(numPings)

	return totalRTT / (time.Duration(packetsRecieved)), loss, totalJitter / time.Duration(packetsRecieved-1), nil

}

func speedTest(testFileUrl string) (float64, error) {
	client := &http.Client{
		Timeout: 60 * time.Second,
	}

	req, err := http.NewRequest("GET", testFileUrl, nil)
	if err != nil {
		return 0, err
	}

	// 3. Pretend to be a browser (This fixes the 403!)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}

	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("%v", resp.StatusCode)
	}

	bytes, err := io.Copy(io.Discard, resp.Body)
	if err != nil {
		return 0, err
	}

	duration := time.Since(start)

	megabits := float64(bytes) * 8 / 1000000
	mbps := megabits / duration.Seconds()

	return mbps, nil

}

func NewPerformanceDiagnostic(numPings int, pingServer string) (PerformanceDiagnostic, error) {
	var pd PerformanceDiagnostic
	pd.numPings = numPings
	pd.pingServer = pingServer
	ping, packetLoss, jitter, err := getAvgRTT(pingServer, numPings)
	if err != nil {
		return pd, err
	}
	pd.packetLoss = packetLoss
	pd.ping = ping
	pd.jitter = jitter
	downloadSpeed, err := speedTest("http://ipv4.download.thinkbroadband.com/100MB.zip")
	if err != nil {
		return pd, err
	}
	pd.downloadSpeed = downloadSpeed

	return pd, nil
}

func (d *Diagnostic) runPerformanceDiagnostic(numPings int, pingServer string) error {
	pd, err := NewPerformanceDiagnostic(numPings, pingServer)
	if err != nil {
		return err
	}
	d.performanceDiagnostic = pd
	d.diagnosticsComplete["performance"] = true
	return nil
}

func (p PerformanceDiagnostic) getSynopsis() Synopsis {
	lossPercent := p.packetLoss * 100
	jitterMs := p.jitter.Milliseconds()
	latencyMs := p.ping.Milliseconds()

	// 1. CRITICAL: Packet Loss (The biggest connection killer)
	if lossPercent > 5.0 {
		return NewSynopsis(
			"Unstable Connection 🟥",
			severities["criticalPerformance"],
			fmt.Sprintf("High Packet Loss detected (%.1f%%).", lossPercent),
			"Data is being dropped. Check for Wi-Fi interference, a bad Ethernet cable, or ISP congestion.",
		)
	}

	// 2. MAJOR: Jitter (Ruins video calls and gaming)
	if jitterMs > 30 {
		return NewSynopsis(
			"High Jitter 🟧",
			severities["majorPerformance"],
			fmt.Sprintf("Inconsistent latency detected (%dms jitter).", jitterMs),
			"Your connection speed is fluctuating. Avoid gaming or VoIP calls. Try moving closer to your router.",
		)
	}

	// 3. MAJOR: Latency (The "Lag" factor)
	if latencyMs > 150 {
		return NewSynopsis(
			"High Latency (Lag) 🟧",
			severities["majorPerformance"],
			fmt.Sprintf("Slow response time (%dms ping).", latencyMs),
			"Your packets are taking a long time to travel. This could be due to a VPN, a distant server, or ISP routing issues.",
		)
	}

	// 4. MINOR: Download Speed
	if p.downloadSpeed < 5.0 && p.downloadSpeed > 0 {
		return NewSynopsis(
			"Low Bandwidth 🟨",
			severities["minorPerformance"],
			fmt.Sprintf("Slow download speed (%.2f Mbps).", p.downloadSpeed),
			"Your connection is slow. Large downloads or 4K streaming will be difficult.",
		)
	}

	// 5. SUCCESS: (Optional check for minor loss)
	if lossPercent > 0 {
		return NewSynopsis(
			"Healthy with Minor Loss 🟩",
			severities["n/a"],
			fmt.Sprintf("Stable connection, but %.1f%% loss detected.", lossPercent),
			"The connection is mostly fine, but keep an eye on stability.",
		)
	}

	return successSynopsis
}
