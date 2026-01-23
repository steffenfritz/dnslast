package dnslast

import (
	"log/slog"
	"sync"
)

type StressResult struct {
	hostname string
	ip       string
	err      error
}

// DNSResult holds the result of a DNS query
type DNSResult struct {
	Hostname string
	IP       string
	Err      error
}

// StressTestResult holds statistics from a stress test
type StressTestResult struct {
	SuccessCount int
	ErrorCount   int
}

func dnsWorker(hostnames <-chan string, results chan<- DNSResult, wg *sync.WaitGroup, dnsserver, proto string) {
	defer wg.Done()

	for hostname := range hostnames {
		ip, err := GetA(hostname, dnsserver, proto)
		results <- DNSResult{
			Hostname: hostname,
			IP:       ip,
			Err:      err,
		}
	}
}

// StressTest performs parallel DNS queries with the specified concurrency level
func StressTest(hostnames []string, dnsserver, proto string, concurrency uint, logger *slog.Logger) StressTestResult {
	// Channels erstellen
	hostnamesChan := make(chan string)
	resultsChan := make(chan DNSResult)

	// WaitGroup for Worker
	var wg sync.WaitGroup

	// Start worker
	for i := uint(0); i < concurrency; i++ {
		wg.Add(1)
		go dnsWorker(hostnamesChan, resultsChan, &wg, dnsserver, proto)
	}

	// Goroutine to add hostnames
	go func() {
		for _, hostname := range hostnames {
			hostnamesChan <- hostname
		}
		close(hostnamesChan)
	}()

	// Goroutine to close the result channel
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	// Results
	var result StressTestResult
	for res := range resultsChan {
		if res.Err != nil {
			if logger != nil {
				logger.Error("DNS query failed", "hostname", res.Hostname, "error", res.Err)
			}
			result.ErrorCount++
		} else {
			if logger != nil {
				logger.Info("DNS query succeeded", "hostname", res.Hostname, "ip", res.IP)
			}
			result.SuccessCount++
		}
	}

	return result
}
