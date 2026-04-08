package main

import (
	"time"

	"github.com/pterm/pterm"
)

func Test() {
	pterm.DefaultHeader.Println("urlcheck")

	pterm.Info.Println("starting checks")
	pterm.Success.Println("config loaded")

	err := pterm.DefaultTable.WithHasHeader().WithData(pterm.TableData{
		{"URL", "Status", "Latency"},
		{"https://google.com", "OK", "120ms"},
		{"https://example.com", "FAIL", "timeout"},
	}).Render()
	if err != nil {
		panic(err)
	}

	spinner, err := pterm.DefaultSpinner.Start("Checking URLs...")
	if err != nil {
		panic(err)
	}

	time.Sleep(2 * time.Second)

	spinner.Success("done")
}
