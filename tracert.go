package main

import (
	"fmt"
	"strings"
	"time"

	probing "github.com/prometheus-community/pro-bing"
)

type TraceroutePacket struct {
	step int
	ip   string
	rtt  time.Duration
}

func (trp TraceroutePacket) String() string {
	return fmt.Sprintf("%d\t%s\t%v\n", trp.step, trp.ip, trp.rtt)
}

type TraceRouteInfo struct {
	packets []TraceroutePacket
}

func (tri TraceRouteInfo) String() string {
	var b strings.Builder
	for _, pkt := range tri.packets {
		b.WriteString(pkt.String())
	}

	return b.String()
}

func NewTracerouteInfo() TraceRouteInfo {
	var tri TraceRouteInfo
	tri.packets = make([]TraceroutePacket, 0)
	return tri
}

func handleTraceroutePacket(tri *TraceRouteInfo, pkt *probing.Packet, ttl int, reachedTarget *bool, target string) {
	var trp TraceroutePacket

	trp.step = ttl
	trp.ip = pkt.Addr
	trp.rtt = pkt.Rtt

	tri.packets = append(tri.packets, trp)

	if pkt.IPAddr.String() == target {
		*reachedTarget = true
	}
}

func getTargetIP(target string) (string, error) {
	pinger, err := probing.NewPinger(target)
	if err != nil {
		return "", err
	}

	return pinger.IPAddr().String(), nil

}

func traceroute(hostname string, numHops int) (TraceRouteInfo, error) {
	tri := NewTracerouteInfo()
	fmt.Printf("Traceroute to %s\n", hostname)

	target, err := getTargetIP(hostname)
	if err != nil {
		return tri, err
	}

	for ttl := 1; ttl <= numHops; ttl++ {
		pinger, err := probing.NewPinger(hostname)
		if err != nil {
			return tri, err
		}

		pinger.TTL = ttl
		pinger.Count = 1
		pinger.Timeout = time.Second * 2
		pinger.SetPrivileged(false)

		var reachedTarget bool
		var hopReceivedResponse bool

		pinger.OnRecv = func(pkt *probing.Packet) {
			hopReceivedResponse = true
			handleTraceroutePacket(&tri, pkt, ttl, &reachedTarget, target)
		}

		_ = pinger.Run()
		if !hopReceivedResponse {
			tri.packets = append(tri.packets, TraceroutePacket{
				step: ttl,
				ip:   "* * *",
				rtt:  0,
			})
		}

		if reachedTarget {
			return tri, nil
		}

	}

	return tri, fmt.Errorf("target not reached within %d hops", numHops)
}
