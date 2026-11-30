// Generate the public sign-in QR asset; never accepts input or credentials.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
)

func main() {
	check := flag.Bool("check", false, "check committed public asset")
	flag.Parse()
	code, err := qrcode.New("https://energy-dashboard.nonnast.dev/app/anmelden", qrcode.Medium)
	if err != nil {
		panic(err)
	}
	bitmap := code.Bitmap()
	var svg strings.Builder
	fmt.Fprintf(&svg, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" shape-rendering="crispEdges"><path fill="#fff" d="M0 0h%dv%dH0z"/><g fill="#000">`, len(bitmap), len(bitmap), len(bitmap), len(bitmap))
	for y, row := range bitmap {
		for x, black := range row {
			if black {
				fmt.Fprintf(&svg, `<path d="M%d %dh1v1h-1z"/>`, x, y)
			}
		}
	}
	svg.WriteString("</g></svg>\n")
	if *check {
		existing, readErr := os.ReadFile("../../web/public/assets/login-qr.svg")
		if readErr != nil || !bytes.Equal(existing, []byte(svg.String())) {
			panic("public QR asset differs; regenerate with go run .")
		}
		return
	}
	if err = os.WriteFile("../../web/public/assets/login-qr.svg", []byte(svg.String()), 0644); err != nil {
		panic(err)
	}
}
