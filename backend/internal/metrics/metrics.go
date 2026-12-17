// Copyright (C) 2026 Siddharth H
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.

// Metrics Module - Fetches various metrics for dashboard, reporting, logging, etc.

package metrics

import (
	"fmt"
	"encoding/json"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/net"
// 	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
//	"github.com/shirou/gopsutil/v4/process"

)

// General Fetch Wrapper Function - Input the function and it does the processing for errors and such.

func FetchRaw[T fmt.Stringer] (fn func() (T, error)) json.RawMessage {
	stat, err := fn()
	if err != nil {
		return nil
	}
	return json.RawMessage(stat.String())
}

// Special function for specific slices of a function.
func FetchSliceRaw[T any](fn func() ([]T, error)) json.RawMessage {
	stats, err := fn()
	if err != nil {
		return nil
	}
	bytes, err := json.Marshal(stats)
	if err != nil {
		return nil
	}
	return json.RawMessage(string(bytes))
}

// Dashboard

// Payload

type Dashboard struct {
	Timestamp int64          `json:"timestamp"`
	CPU      json.RawMessage `json:"cpu, omitempty"`
	Memory   json.RawMessage `json:"mem, omitempty"`
	Swap     json.RawMessage `json:"swap, omitempty"`
	Net      json.RawMessage `json:"net, omitempty"`
	Host     json.RawMessage `json:"swap, omitempty"`
	Load     json.RawMessage `json:"load, omitempty"`
}

// Metric Bundling function

func DashboardBundle() (string, error) {
	dash := Dashboard{
		Timestamp: time.Now().Unix(),
	}
	
	var wg sync.WaitGroup
	wg.Add(6)
	
	go func() {
		defer wg.Done()
		dash.CPU = FetchSliceRaw(func() ([]float64, error) {
			return cpu.Percent(time.Second, false) // Note: False here just makes the function return avg of cores. True will make the function give an array of metrics one for each core.
		})
	}()
	
	go func() {
		defer wg.Done()
		dash.Memory = FetchRaw(mem.VirtualMemory)
	}()
	
	go func() {
		defer wg.Done()
		dash.Swap = FetchRaw(mem.SwapMemory)
	}()
	
	go func() {
		defer wg.Done()
		dash.Net = FetchSliceRaw(func() ([]net.IOCountersStat, error) {
			return net.IOCounters(false) // False makes it sum up the network traffic. True breaks it down into interfaces.
		})
	}()
	
	go func() {
		defer wg.Done()
		dash.Host = FetchRaw(host.Info)
	}()
	
	go func() {
		defer wg.Done()
		dash.Load = FetchRaw(load.Avg)
	}()
	
	wg.Wait()
	
	out, err := json.Marshal(dash)
	if err != nil {
		return "", err
	}
	return string(out), nil
}
