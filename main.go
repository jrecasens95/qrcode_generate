package main

import (
	"flag"
	"fmt"
	"github.com/skip2/go-qrcode"
	"os"
	"strings"
)

func main() {
	content := flag.String("content", "", "Text or URL to encode in the QR code")
	output := flag.String("output", "qr.png", "Output PNG file path")
	size := flag.Int("size", 256, "Image size in pixels")
	level := flag.String("level", "medium", "Error correction level: low, medium, high, highest")

	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "QR Code Generator\n\n")
		fmt.Fprintf(flag.CommandLine.Output(), "Usage:\n  %s -content <text-or-url> [-output qr.png] [-size 256] [-level medium]\n\n", os.Args[0])
		fmt.Fprintf(flag.CommandLine.Output(), "Flags:\n")
		flag.PrintDefaults()
		fmt.Fprintf(flag.CommandLine.Output(), "\nExamples:\n")
		fmt.Fprintf(flag.CommandLine.Output(), "  %s -content \"https://example.com\"\n", os.Args[0])
		fmt.Fprintf(flag.CommandLine.Output(), "  %s -content \"Hello world\" -output hello.png -size 512 -level high\n", os.Args[0])
	}

	flag.Parse()

	if strings.TrimSpace(*content) == "" {
		fmt.Fprintln(os.Stderr, "error: -content is required")
		flag.Usage()
		os.Exit(1)
	}

	if *size <= 0 {
		fmt.Fprintln(os.Stderr, "error: -size must be greater than 0")
		os.Exit(1)
	}

	recoveryLevel, err := parseRecoveryLevel(*level)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if err := qrcode.WriteFile(*content, recoveryLevel, *size, *output); err != nil {
		fmt.Fprintf(os.Stderr, "error generating QR code: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("QR code generated in %s\n", *output)
}

func parseRecoveryLevel(level string) (qrcode.RecoveryLevel, error) {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "low":
		return qrcode.Low, nil
	case "medium":
		return qrcode.Medium, nil
	case "high":
		return qrcode.High, nil
	case "highest":
		return qrcode.Highest, nil
	default:
		return qrcode.Medium, fmt.Errorf("invalid -level %q (use low, medium, high, highest)", level)
	}
}
