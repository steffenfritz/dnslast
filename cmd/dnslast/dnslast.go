package main

/*  <one line to give the program's name and a brief idea of what it does.>
    Copyright (C) <year>  <name of author>

    This program is free software: you can redistribute it and/or modify
    it under the terms of the GNU General Public License as published by
    the Free Software Foundation, either version 3 of the License, or
    (at your option) any later version.

    This program is distributed in the hope that it will be useful,
    but WITHOUT ANY WARRANTY; without even the implied warranty of
    MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
    GNU General Public License for more details.

    You should have received a copy of the GNU General Public License
    along with this program.  If not, see <https://www.gnu.org/licenses/>.
*/

import (
	"log"
	"log/slog"
	"os"
	"time"

	flag "github.com/spf13/pflag"
	dnslast "github.com/steffenfritz/dnslast"
)

// tsStartedFormated is the formated timestamp when dnslast was started
var tsStartedFormated string

// logger is the structured logger that is used for all logging levels
var logger *slog.Logger

func init() {
	tsStarted := time.Now()
	tsStartedFormated = tsStarted.Format("2006-01-02_15:04:05")
	logger = slog.New(slog.NewTextHandler(os.Stdout, nil))
}

func main() {

	allowfile := flag.StringP("allowlist", "a", "", "Allowlist file for DNS queries")
	blockfile := flag.StringP("blocklist", "b", "", "Blocklist file for DNS queries")
	dnsserver := flag.StringP("dnsserver", "d", "", "DNS server to use for DNS queries")
	proto := flag.StringP("proto", "p", "udp", "Protocol to use for DNS queries")
	stress := flag.UintP("stress", "S", 0, "Concurrent requests per second, expects unsigned integer")
	stressfile := flag.StringP("stresslist", "s", "", "Stress list file for DNS queries")
	version := flag.BoolP("version", "V", false, "Print version and license and exit")

	flag.Parse()

	// after printing the version and copyright information we quit
	if *version {
		dnslast.PrintInfo()
		os.Exit(0)
	}

	if *dnsserver == "" {
		log.Fatal("-dnsserver is required")
		os.Exit(1)
	}

	if *allowfile != "" {
		a_file, err := dnslast.ReadFile(*allowfile)
		println(a_file)
		if err != nil {
			log.Fatal(err)
		}
	}

	if *blockfile != "" {
		b_file, err := dnslast.ReadFile(*blockfile)
		println(b_file)
		if err != nil {
			log.Fatal(err)
		}
	}

	// stress does not use allowfile or blockfile. So if this flag is used we can exit after the stress test.
	if *stress > 0 {
		if *blockfile != "" || *allowfile != "" {
			log.Fatal("-stresslist and allow / block lists are mutually exclusive")
		}

		if *stressfile == "" {
			log.Fatal("-stresslist is required when using -stress")
		}
		s_file, err := dnslast.ReadFile(*stressfile)
		if err != nil {
			log.Fatal(err)
		}

		dnslast.StressTest(s_file, *dnsserver, *proto, *stress, logger)

		return
	}

	ip, err := dnslast.GetA("google.de", "192.168.1.100", *proto)
	if err != nil {
		log.Fatal(err)
	}
	println(ip)
}
