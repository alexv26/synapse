package main

import (
	"errors"
	"fmt"
	"io"
	"net"
)

type InterfaceStatus struct {
	running  bool
	adminUp  bool
	loopback bool
	p2p      bool // point-to-point
}

func (is InterfaceStatus) String() string {
	// Interface enabled/disabled
	if !is.adminUp {
		if is.loopback {
			return "Disabled (loopback interface)"
		}
		return "Not Connected 🟥 (WiFi Off/Cable Unplugged)"
	}

	// From here on, interface is enabled
	connection := "Not connected 🟥"
	if is.running {
		connection = "Connected 🟩"
	}

	return fmt.Sprintf("%s", connection)
}

type Interface struct {
	net.Interface
	Status InterfaceStatus
	IPv4   []net.IP
	IPv6   []net.IP
}

func (intf Interface) Render(w io.Writer) {

	name := intf.Name
	if name == "" {
		name = "Unknown ⚪️"
	}
	kind := "Network"
	if intf.Status.loopback {
		kind = "Loopback"
	} else if intf.Status.p2p {
		kind = "Point-to-point"
	}

	// 1. Header Line
	fmt.Fprintf(w, "%s Interface:\t%s\n", kind, name)

	// 2. MAC Address (only if applicable)
	if len(intf.HardwareAddr) > 0 && !intf.Status.loopback {
		fmt.Fprintf(w, "MAC Address:\t%s\n", intf.HardwareAddr)
	}

	// 3. Status
	fmt.Fprintf(w, "Status:\t%s\n", intf.Status.String())

	// 4. IPv4 Addresses - Each on its own line, tab-aligned
	for i, ip := range intf.IPv4 {
		label := ""
		if i == 0 {
			label = "IPv4 Addresses:"
		}
		fmt.Fprintf(w, "%s\t[%d] %s\n", label, i+1, ip.String())
	}
	fmt.Fprintln(w, "\t")

	// 5. IPv6 Addresses - Each on its own line, tab-aligned
	for i, ip := range intf.IPv6 {
		label := ""
		if i == 0 {
			label = "IPv6 Addresses:"
		}
		fmt.Fprintf(w, "%s\t[%d] %s\n", label, i+1, ip.String())
	}

}

func parseInterfaceFlags(f net.Flags) InterfaceStatus {
	// Administrative Up
	up := (f >> 0 & 1) == 1
	running := (f >> 5 & 1) == 1
	loopback := (f >> 2 & 1) == 1
	p2p := (f >> 3 & 1) == 1

	return InterfaceStatus{running, up, loopback, p2p}
}

func NewInterface(intf net.Interface) Interface {
	status := parseInterfaceFlags(intf.Flags)
	retIntf := Interface{
		Interface: intf,
		Status:    status,
	}

	addrs, err := intf.Addrs()
	if err != nil {
		return retIntf
	}

	// Get IP addresses
	for _, addr := range addrs {
		var ip net.IP

		switch v := addr.(type) {
		case *net.IPNet:
			ip = v.IP
		case *net.IPAddr:
			ip = v.IP
		}

		if ip == nil {
			continue
		}

		if ip.To4() != nil {
			retIntf.IPv4 = append(retIntf.IPv4, ip)
		} else {
			retIntf.IPv6 = append(retIntf.IPv6, ip)
		}
	}

	return retIntf
}

func getInterfaces(onlyWithIPs bool) ([]Interface, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	var retIfs []Interface
	for _, intf := range interfaces {
		i := NewInterface(intf)
		if i.Status.p2p == false && i.Status.loopback == false && i.Status.running == true {
			if onlyWithIPs && !(len(i.IPv4) > 0 || len(i.IPv6) > 0) {
				continue
			}
			retIfs = append(retIfs, i)
		}
	}

	return retIfs, nil
}

func getInternetInterface(interfaces []Interface) (Interface, net.IP, error) {
	// Using the "UDP trick". No packets actually sent.
	conn, connErr := net.Dial("udp", "8.8.8.8:80")
	if connErr != nil {
		return Interface{}, nil, connErr
	}
	defer conn.Close()
	localAddr := conn.LocalAddr().(*net.UDPAddr).IP

	// figure out which interface contains this IP
	for _, intf := range interfaces {
		// Check IPv4 addrs
		for _, ip4addr := range intf.IPv4 {
			if ip4addr.Equal(localAddr) {
				return intf, localAddr, nil
			}
		}

		// Check IPv6 addrs
		for _, ip6addr := range intf.IPv6 {
			if ip6addr.Equal(localAddr) {
				return intf, localAddr, nil
			}
		}
	}

	return Interface{}, nil, errors.New("No internet-facing interface found.")
}

func (d *Diagnostic) runInterfaceDiagnostic() error {
	interfaces, getInterfacesErr := getInterfaces(true)
	if getInterfacesErr != nil {
		return getInterfacesErr
	}
	d.connectedInterfaces = interfaces
	internetInterface, mainIP, getInternetInterfaceErr := getInternetInterface(interfaces)
	if getInternetInterfaceErr != nil {
		return getInternetInterfaceErr
	}
	d.internetInterface = internetInterface
	d.mainIP = mainIP

	d.diagnosticsComplete["interfaceDiagnostic"] = true
	return nil
}

func (i Interface) getSynopsis() Synopsis {
	if !i.Status.running {
		return NewSynopsis(
			"No Connection",
			severities["noInternetConnection"],
			"Hardware/Interface Off",
			"Turn on Wi-Fi.")
	}
	return successSynopsis
}
