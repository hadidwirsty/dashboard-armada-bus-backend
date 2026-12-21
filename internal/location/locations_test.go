package location

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestLocationJSONTags(t *testing.T) {
	sample := Location{
		BusID:      "KRD-014",
		Latitude:   -6.9840,
		Longitude:  110.4090,
		RecordedAt: 1796086800,
	}

	raw, err := json.Marshal(sample)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	payload := string(raw)
	for _, wantKey := range []string{`"bus_id":"KRD-014"`, `"latitude":-6.984`, `"longitude":110.409`, `"recorded_at":1796086800`} {
		if !strings.Contains(payload, wantKey) {
			t.Fatalf("JSON payload %s missing %s", payload, wantKey)
		}
	}
}

func TestValidateLocation(t *testing.T) {
	tests := []struct {
		name        string
		input       Location
		wantErr     bool
		wantErrText string
	}{
		{
			name:    "valid sample",
			input:   Location{BusID: "KRD-014", Latitude: -6.9840, Longitude: 110.4090, RecordedAt: 1796086800},
			wantErr: false,
		},
		{
			name: "empty bus_id",
			input: Location{
				BusID:      "",
				Latitude:   -6.9840,
				Longitude:  110.4090,
				RecordedAt: 1796086800,
			},
			wantErr:     true,
			wantErrText: "bus_id is required",
		},
		{
			name: "latitude out of range",
			input: Location{
				BusID:      "KRD-014",
				Latitude:   91,
				Longitude:  110.4090,
				RecordedAt: 1796086800,
			},
			wantErr:     true,
			wantErrText: "latitude is out of range",
		},
		{
			name: "longitude out of range",
			input: Location{
				BusID:      "KRD-014",
				Latitude:   -6.9840,
				Longitude:  181,
				RecordedAt: 1796086800,
			},
			wantErr:     true,
			wantErrText: "longitude is out of range",
		},
		{
			name: "zero recorded_at",
			input: Location{
				BusID:      "KRD-014",
				Latitude:   -6.9840,
				Longitude:  110.4090,
				RecordedAt: 0,
			},
			wantErr:     true,
			wantErrText: "recorded_at is required",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateLocation(tc.input)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ValidateLocation() error = %v, wantErr %v", err, tc.wantErr)
			}
			if tc.wantErr && err.Error() != tc.wantErrText {
				t.Fatalf("ValidateLocation() error = %q, want %q", err.Error(), tc.wantErrText)
			}
		})
	}
}

func TestLatest(t *testing.T) {
	tests := []struct {
		name           string
		input          []Location
		wantRecordedAt int64
		wantOK         bool
	}{
		{
			name:           "unsorted samples",
			input:          sampleLocations(),
			wantRecordedAt: 1796086812,
			wantOK:         true,
		},
		{
			name:           "empty slice",
			input:          []Location{},
			wantRecordedAt: 0,
			wantOK:         false,
		},
		{
			name:           "nil slice",
			input:          []Location(nil),
			wantRecordedAt: 0,
			wantOK:         false,
		},
		{
			name: "single element match",
			input: []Location{
				{BusID: "KRD-014", Latitude: -6.9840, Longitude: 110.4090, RecordedAt: 1796086812},
			},
			wantRecordedAt: 1796086812,
			wantOK:         true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := Latest(tc.input)
			if ok != tc.wantOK {
				t.Fatalf("Latest() ok = %v, want %v", ok, tc.wantOK)
			}
			if ok && got.RecordedAt != tc.wantRecordedAt {
				t.Fatalf("Latest() recorded_at = %d, want %d", got.RecordedAt, tc.wantRecordedAt)
			}
		})
	}
}

func TestInRange(t *testing.T) {
	tests := []struct {
		name           string
		input          []Location
		start          int64
		end            int64
		wantLen        int
		wantRecordedAt []int64
	}{
		{
			name:           "range match 3 data",
			input:          sampleLocations(),
			start:          1796086803,
			end:            1796086809,
			wantLen:        3,
			wantRecordedAt: []int64{1796086803, 1796086806, 1796086809},
		},
		{
			name:           "range outside data",
			input:          sampleLocations(),
			start:          1796086900,
			end:            1796087000,
			wantLen:        0,
			wantRecordedAt: []int64{},
		},
		{
			name:           "empty slice",
			input:          []Location{},
			start:          1796086803,
			end:            1796086809,
			wantLen:        0,
			wantRecordedAt: []int64{},
		},
		{
			name:           "nil slice",
			input:          []Location(nil),
			start:          1796086803,
			end:            1796086809,
			wantLen:        0,
			wantRecordedAt: []int64{},
		},
		{
			name: "single element match",
			input: []Location{
				{BusID: "KRD-014", Latitude: -6.9845, Longitude: 110.4090, RecordedAt: 1796086806},
			},
			start:          1796086803,
			end:            1796086809,
			wantLen:        1,
			wantRecordedAt: []int64{1796086806},
		},
		{
			name:           "start equals end",
			input:          sampleLocations(),
			start:          1796086806,
			end:            1796086806,
			wantLen:        1,
			wantRecordedAt: []int64{1796086806},
		},
		{
			name:           "start greater than end",
			input:          sampleLocations(),
			start:          1796086809,
			end:            1796086803,
			wantLen:        0,
			wantRecordedAt: []int64{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := InRange(tc.input, tc.start, tc.end)
			if got == nil {
				t.Fatal("InRange() returned nil, want non-nil slice")
			}
			if len(got) != tc.wantLen {
				t.Fatalf("InRange() len = %d, want %d", len(got), tc.wantLen)
			}
			for i, want := range tc.wantRecordedAt {
				if got[i].RecordedAt != want {
					t.Fatalf("InRange()[%d].RecordedAt = %d, want %d", i, got[i].RecordedAt, want)
				}
			}
		})
	}
}
