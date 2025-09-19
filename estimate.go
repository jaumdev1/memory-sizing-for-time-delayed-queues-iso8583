package main

import "fmt"

type Estimate struct {
	InFlight      int
	PayloadBytes  int64
	TotalBytes    int64
	PayloadMiB    float64
	TotalMiB      float64
	OverheadPct   float64
	TPS           int
	RetentionSecs int
	MsgBytes      int
}

func EstimateRAM(tps, retentionSecs, msgBytes int, overheadPct float64) Estimate {
	inFlight := tps * retentionSecs
	payloadBytes := int64(inFlight) * int64(msgBytes)
	totalBytes := int64(float64(payloadBytes) * (1.0 + overheadPct))

	const MiB = 1024 * 1024
	return Estimate{
		InFlight:      inFlight,
		PayloadBytes:  payloadBytes,
		TotalBytes:    totalBytes,
		PayloadMiB:    float64(payloadBytes) / float64(MiB),
		TotalMiB:      float64(totalBytes) / float64(MiB),
		OverheadPct:   overheadPct,
		TPS:           tps,
		RetentionSecs: retentionSecs,
		MsgBytes:      msgBytes,
	}
}

func main() {
	const (
		tps           = 500
		retentionSecs = 8
		msgBytes      = 8 * 1024 
		overheadPct   = 0.30    
	)

	e := EstimateRAM(tps, retentionSecs, msgBytes, overheadPct)

	fmt.Printf("=== RAM Estimate ===\n")
	fmt.Printf("TPS: %d | Retention: %ds | Avg size: %d bytes | Overhead: %.0f%%\n",
		e.TPS, e.RetentionSecs, e.MsgBytes, e.OverheadPct*100)
	fmt.Printf("In-flight messages: %d\n", e.InFlight)
	fmt.Printf("RAM (payload only): %.2f MiB (%d bytes)\n", e.PayloadMiB, e.PayloadBytes)
	fmt.Printf("RAM (with overhead): %.2f MiB (%d bytes)\n", e.TotalMiB, e.TotalBytes)
}
