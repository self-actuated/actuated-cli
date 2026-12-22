package cmd

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestProfilePressureModels(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		want map[string]float64
	}{
		{"legacy", `{"job_id":"123","total_cpu":4}`, nil},
		{"pressure including zero", `{"job_id":"123","total_cpu":4,"cpu_pressure_waiting_seconds":0,"io_pressure_waiting_seconds":1.25,"io_pressure_stalled_seconds":0.5}`, map[string]float64{
			"cpu_pressure_waiting_seconds": 0,
			"io_pressure_waiting_seconds":  1.25,
			"io_pressure_stalled_seconds":  0.5,
		}},
		{"partial pressure", `{"job_id":"123","total_cpu":4,"cpu_pressure_waiting_seconds":2.5}`, map[string]float64{
			"cpu_pressure_waiting_seconds": 2.5,
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var summaries []ProfileSummary
			if err := json.Unmarshal([]byte("["+tc.body+"]"), &summaries); err != nil {
				t.Fatal(err)
			}
			var detail ProfileSnapshot
			if err := json.Unmarshal([]byte(tc.body), &detail); err != nil {
				t.Fatal(err)
			}
			if len(summaries) != 1 || summaries[0].JobID != "123" || detail.JobID != "123" {
				t.Fatal("existing job IDs changed")
			}
			summary := summaries[0]
			if summary.TotalCPU == nil || *summary.TotalCPU != 4 || detail.TotalCPU == nil || *detail.TotalCPU != 4 {
				t.Fatal("existing CPU counts changed")
			}
			for model, fields := range map[string]map[string]*float64{
				"summary": {
					"cpu_pressure_waiting_seconds": summary.CPUPressureWaitingSeconds,
					"io_pressure_waiting_seconds":  summary.IOPressureWaitingSeconds,
					"io_pressure_stalled_seconds":  summary.IOPressureStalledSeconds,
				},
				"detail": {
					"cpu_pressure_waiting_seconds": detail.CPUPressureWaitingSeconds,
					"io_pressure_waiting_seconds":  detail.IOPressureWaitingSeconds,
					"io_pressure_stalled_seconds":  detail.IOPressureStalledSeconds,
				},
			} {
				for name, got := range fields {
					want, present := tc.want[name]
					if (got != nil) != present {
						t.Fatalf("%s %s presence: got %t, want %t", model, name, got != nil, present)
					}
					if present && *got != want {
						t.Fatalf("%s %s: got %f, want %f", model, name, *got, want)
					}
				}
			}
		})
	}
}

func TestPrintProfileJSONPreservesPressure(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
	}{
		{"legacy", `{"job_id":"123","total_cpu":4}`},
		{"pressure including zero", `{"job_id":"123","cpu_pressure_waiting_seconds":0,"io_pressure_waiting_seconds":1.25,"io_pressure_stalled_seconds":0.5}`},
		{"partial and future fields", `{"job_id":"123","cpu_pressure_waiting_seconds":2.5,"future_metric":{"value":0}}`},
	} {
		for _, shape := range []struct {
			name string
			body string
		}{
			{"detail", tc.body},
			{"summary list", "[" + tc.body + "]"},
		} {
			t.Run(tc.name+"/"+shape.name, func(t *testing.T) {
				var output bytes.Buffer
				if err := printProfileJSON(&output, []byte(shape.body)); err != nil {
					t.Fatal(err)
				}
				var want, got any
				if err := json.Unmarshal([]byte(shape.body), &want); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal(output.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("JSON output changed: got %s, want %s", output.String(), shape.body)
				}
			})
		}
	}
}

func TestProfileUsage(t *testing.T) {
	total := 8.0
	available := 2.0
	if got, want := profileUsage(&total, &available), "6.00/8.00GB (75%)"; got != want {
		t.Fatalf("want %q, got %q", want, got)
	}
	if got := profileUsage(nil, &available); got != "n/a" {
		t.Fatalf("want n/a for unavailable total, got %q", got)
	}
}

func TestProfileDetailsFormatsRawMemoryBytes(t *testing.T) {
	total := 12_260_000_000.0
	available := 9_920_000_000.0
	var output bytes.Buffer

	printProfileDetails(&output, ProfileSnapshot{
		TotalMemoryBytes:        &total,
		MinAvailableMemoryBytes: &available,
	})

	for _, want := range []string{"12.26GB", "9.92GB"} {
		if !strings.Contains(output.String(), want) {
			t.Fatalf("want output to contain %q, got:\n%s", want, output.String())
		}
	}
}
