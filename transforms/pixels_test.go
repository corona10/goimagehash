package transforms

import (
	"reflect"
	"testing"
)

func TestFlattenPixelsRectangular(t *testing.T) {
	for _, pixels := range [][][]float64{
		{{1, 2, 3}, {4, 5, 6}},
		{{1, 2}, {3, 4}, {5, 6}},
	} {
		got := FlattenPixels(pixels, len(pixels[0]), len(pixels))
		want := []float64{1, 2, 3, 4, 5, 6}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("FlattenPixels(%v) = %v, want %v", pixels, got, want)
		}
	}
}
