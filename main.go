package main

import (
	"flag"
	"fmt"
	"log"
)

type DFlags struct {
    doPerformanceDiagnostic bool
    showDetails bool
}

func main() {

    // flags
    bypassDiag := flag.Bool("bypassPerformanceDiagnostic", false, "bypass performance diagnostic")
    hideDetails := flag.Bool("hideDetails", false, "hide details")
    flag.Parse()
    diagnosticFlags := DFlags{
            doPerformanceDiagnostic: !*bypassDiag, 
            showDetails:             !*hideDetails,
        }

    d, diagnosticErr := run_diagnostic(diagnosticFlags)
    
    // Always analyze what we HAVE gathered so far
    d.analyze()
    
    // Print the diagnostic report once
    fmt.Println(d)

    // If there was a fatal error (like no interface), exit with the message
    if diagnosticErr != nil {
        // Use log.Printf or fmt.Println instead of Fatalln to avoid 
        // a redundant "exit status 1" if you want it to look cleaner.
        log.Fatalf("Diagnostic stopped: %v\n", diagnosticErr)
    }
}