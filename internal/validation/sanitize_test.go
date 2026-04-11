package validation

import "testing"

func TestSanitizeMarkdown_dataURLs(t *testing.T) {
	t.Parallel()
	const img = "![](data:image/png;base64,QUJDRA==)"
	const evil = "x data:text/html;base64,PHNjcmlwdD4= y"
	outImg := SanitizeMarkdown(img)
	if outImg != img {
		t.Fatalf("image data URL stripped: %q", outImg)
	}
	outEvil := SanitizeMarkdown(evil)
	if outEvil == evil || len(outEvil) >= len(evil) {
		t.Fatalf("non-image data URL should be removed or shortened: %q", outEvil)
	}
}
