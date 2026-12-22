package cmd

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestProfilePressureJSON(t *testing.T) {
	for _, target := range []struct {
		name string
		new  func() any
	}{
		{"summary", func() any { return &ProfileSummary{} }},
		{"details", func() any { return &ProfileSnapshot{} }},
	} {
		t.Run(target.name, func(t *testing.T) {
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
					profile := target.new()
					if err := json.Unmarshal([]byte(tc.body), profile); err != nil {
						t.Fatal(err)
					}
					data, err := json.Marshal(profile)
					if err != nil {
						t.Fatal(err)
					}
					var fields map[string]json.RawMessage
					if err := json.Unmarshal(data, &fields); err != nil {
						t.Fatal(err)
					}
					if string(fields["job_id"]) != `"123"` || string(fields["total_cpu"]) != "4" {
						t.Fatalf("existing profile fields changed: %s", data)
					}
					for _, name := range []string{"cpu_pressure_waiting_seconds", "io_pressure_waiting_seconds", "io_pressure_stalled_seconds"} {
						want, present := tc.want[name]
						raw, gotPresent := fields[name]
						if gotPresent != present {
							t.Fatalf("%s presence: got %t, want %t", name, gotPresent, present)
						}
						if present {
							var got float64
							if err := json.Unmarshal(raw, &got); err != nil || got != want {
								t.Fatalf("%s: got %s, want %f", name, raw, want)
							}
						}
					}
				})
			}
		})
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
