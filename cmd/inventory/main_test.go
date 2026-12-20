package main

import (
	"reflect"
	"testing"
)

func TestParseReplayIDFlag(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		flag    string
		want    []int64
		wantErr bool
	}{
		{"empty", "", "-skus", []int64{}, false},
		{"single", "1", "-skus", []int64{1}, false},
		{"comma and whitespace", " 1, 2 ,,3 ", "-warehouses", []int64{1, 2, 3}, false},
		{"zero", "0", "-skus", nil, true},
		{"negative", "-1", "-warehouses", nil, true},
		{"not a number", "x", "-skus", nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseReplayIDFlag(tc.raw, tc.flag)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err=%v wantErr=%v", err, tc.wantErr)
			}
			if !tc.wantErr && !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("ids=%v, want %v", got, tc.want)
			}
		})
	}
}
