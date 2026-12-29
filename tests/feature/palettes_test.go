package feature_test

import (
	"testing"

	"app/tests"
)

func TestHomeShowsCitrusClub(t *testing.T) {
	tests.New(t).Get("/").AssertOK().AssertInertia("Palette").
		AssertProp("palette.name", "Citrus Club").
		AssertPropCount("palette.colours", 5).
		AssertProp("palette.colours.0.hex", "#FF8776")
}

func TestShareAndDownloadUseTheSameSwatches(t *testing.T) {
	client := tests.New(t)
	client.Get("/p/01234").AssertOK().
		AssertProp("palette.code", "01234").
		AssertProp("palette.colours.1.name", "Cherry").
		AssertProp("palette.colours.4.hex", "#92DCE6")

	client.Get("/p/01234/palette.css").AssertOK().
		AssertDownload("pigment-01234.css").
		AssertSee("--colour-2: #C72C55").
		AssertSee("--colour-5: #92DCE6")
}

func TestInvalidPalettesAreNotFound(t *testing.T) {
	client := tests.New(t)
	for _, code := range []string{"1234", "0000z", "012345"} {
		client.Get("/p/" + code).AssertNotFound()
		client.Get("/p/" + code + "/palette.css").AssertNotFound()
	}
}
