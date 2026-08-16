package domain

import (
	"strings"
	"testing"
	"time"
)

// TestFireIncidentWithoutAPhotoIsRefused covers the reporting rule that matters
// most: a fire report has to carry a geotagged, timestamped photo. Rangers
// report from a handheld in the field, where the camera can fail, the photo can
// be dropped by an offline buffer, or the app can simply be used wrongly, so a
// fire report arriving with no photo at all is an ordinary thing to receive and
// has to be answered with a refusal the ranger can act on.
func TestFireIncidentWithoutAPhotoIsRefused(t *testing.T) {
	at := time.UnixMilli(1_000_000)
	here := Coord{Lat: 30, Lng: 100}

	bare := Incident{Type: IncidentFire, Coord: here, At: at}
	err := bare.Validate()
	if err == nil {
		t.Fatal("a fire report with no photo must be refused")
	}
	if !strings.Contains(err.Error(), "photo") {
		t.Fatalf("the refusal reads %q and says nothing about a photo", err)
	}

	// A photo that carries neither a position nor a time is no better.
	for _, photo := range []*Photo{
		{Data: []byte("png")},
		{Data: []byte("png"), Coord: here},
		{Data: []byte("png"), At: at},
	} {
		incomplete := Incident{Type: IncidentFire, Coord: here, At: at, Photo: photo}
		if err := incomplete.Validate(); err == nil {
			t.Fatalf("a fire photo %+v must be refused", photo)
		}
	}

	// A complete photo is accepted.
	good := Incident{Type: IncidentFire, Coord: here, At: at,
		Photo: &Photo{Data: []byte("png"), Coord: here, At: at}}
	if err := good.Validate(); err != nil {
		t.Fatalf("a complete fire report: %v", err)
	}

	// The photo rule is specific to fire: the other kinds are reported without
	// one, and are not tripped up by the missing pointer either.
	for _, kind := range []IncidentType{IncidentPoaching, IncidentPest} {
		other := Incident{Type: kind, Coord: here, At: at}
		if err := other.Validate(); err != nil {
			t.Fatalf("a %s report without a photo: %v", kind, err)
		}
	}

	// The rest of the reporting rules still hold, whatever the photo looks like.
	for _, bad := range []Incident{
		{Coord: here, At: at},
		{Type: IncidentFire, Coord: here},
		{Type: IncidentFire, At: at, Photo: &Photo{Data: []byte("png"), Coord: here, At: at}},
		{Type: IncidentPest, At: at},
	} {
		if err := bad.Validate(); err == nil {
			t.Fatalf("%+v must be refused", bad)
		}
	}

	// And a refusal is a refusal every time it is asked, not once.
	for i := 0; i < 3; i++ {
		if err := bare.Validate(); err == nil {
			t.Fatalf("attempt %d: a fire report with no photo must be refused", i+1)
		}
	}
}
