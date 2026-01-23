package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type ExternalNetworkInfo struct {
	PublicIP string
	ISP      string
	Location string
	NAT      bool
}

func NewExternalNetworkInfo() (ExternalNetworkInfo, error) {
	var eni ExternalNetworkInfo
	ispInfo, err := getISPInfo()
	if err != nil {
		return ExternalNetworkInfo{}, err
	}

	eni.PublicIP = ispInfo.Query
	eni.ISP = ispInfo.ISP
	// Using fmt.Sprintf makes building strings much cleaner
	eni.Location = fmt.Sprintf("%s, %s, %s", ispInfo.City, ispInfo.RegionName, ispInfo.Country)

	return eni, nil
}

// Google Gemini generated
type ISPInfo struct {
	Status     string `json:"status"`
	Country    string `json:"country"`
	RegionName string `json:"regionName"`
	City       string `json:"city"`
	ISP        string `json:"isp"`
	Org        string `json:"org"`
	AS         string `json:"as"`
	Query      string `json:"query"` // This is your Public IP
}

// Google Gemini generated
func getISPInfo() (*ISPInfo, error) {
	client := &http.Client{Timeout: 5 * time.Second}

	// We use JSON for easy parsing
	resp, err := client.Get("http://ip-api.com/json/")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var info ISPInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, err
	}

	return &info, nil
}

func (d *Diagnostic) getExternalNetworkInfo() error {
	eni, err := NewExternalNetworkInfo()
	if err != nil {
		return err
	}
	eni.NAT = eni.PublicIP != d.mainIP.String()
	d.externalNetworkInfo = eni

	d.diagnosticsComplete["externalNetworkInfo"] = true
	return nil

}

func (eni ExternalNetworkInfo) Render(w io.Writer) {
	fmt.Fprintf(w, "Public IP:\t%s\n", eni.PublicIP)
	fmt.Fprintf(w, "ISP / Org:\t%s\n", eni.ISP)
	fmt.Fprintf(w, "Location:\t%s\n", eni.Location)
	var natStr string
	if eni.NAT {
		natStr = "Detected"
	} else {
		natStr = "Not detected"
	}

	fmt.Fprintf(w, "NAT:\t%s\n", natStr)

}
