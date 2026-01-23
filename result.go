package dnslast

import "time"

type ScanResult struct {
	DNSserver      string
	StartTime      time.Time
	EndTime        time.Time
	QueriesInLists int
	QueriesSent    int
	SumAsExpected  int
}

type QueryResult struct {
	QueryAddress string
	StartTime    time.Time
	EndTime      time.Time
	Duration     time.Duration
	DNSAnswer    string
	AsExpected   bool
}
