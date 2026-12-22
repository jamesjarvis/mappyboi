package transform

import (
	"math"
	"math/rand"
	"testing"

	"github.com/jamesjarvis/mappyboi/v2/pkg/types"
)

func TestWithGridMovesPointsAtMostHalfACellDiagonal(t *testing.T) {
	original := make([]types.Location, 10000)
	for i := range original {
		original[i] = types.Location{Latitude: rand.Float64()*140 - 70, Longitude: rand.Float64()*360 - 180}
	}
	got, err := WithGrid(100)(types.LocationHistory{Data: append([]types.Location(nil), original...)})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Data) != len(original) {
		t.Fatalf("got %d points, want all %d kept", len(got.Data), len(original))
	}
	for i, p := range got.Data {
		o := original[i]
		moved := metresPerDegree * math.Hypot(p.Latitude-o.Latitude, (p.Longitude-o.Longitude)*math.Cos(o.Latitude*math.Pi/180))
		if moved > 73 {
			t.Fatalf("%v, %v moved %.1fm, want at most about 71m", o.Latitude, o.Longitude, moved)
		}
	}
}

func TestWithGridMergesNearbyPoints(t *testing.T) {
	var lh types.LocationHistory
	for i := 0; i < 10000; i++ {
		lh.Data = append(lh.Data, types.Location{Latitude: 51.5 + rand.Float64()*0.009, Longitude: -0.1 + rand.Float64()*0.0144})
	}
	got, err := WithGrid(100)(lh)
	if err != nil {
		t.Fatal(err)
	}
	places := map[[2]float64]bool{}
	for _, p := range got.Data {
		places[[2]float64{p.Latitude, p.Longitude}] = true
	}
	if len(places) < 80 || len(places) > 150 {
		t.Errorf("a 1km square became %d places, want about 100", len(places))
	}
}

func TestWithGridRejectsBadSizes(t *testing.T) {
	for _, metres := range []float64{0, -100, math.NaN(), math.Inf(1)} {
		if _, err := WithGrid(metres)(types.LocationHistory{}); err == nil {
			t.Errorf("WithGrid(%v) returned no error", metres)
		}
	}
}
