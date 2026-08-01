package pinteresturl

import (
	"encoding/json"
	"testing"
)

func TestParseAndNormalizePins(t *testing.T) {
	tests := []struct {
		input string
		id    string
	}{
		{"https://de.pinterest.com/pin/987654321/?utm_source=test", "987654321"},
		{"https://www.pinterest.com/pin/roasted-pineapple--68746366275/extra-slug", "68746366275"},
	}
	for _, test := range tests {
		parsed, err := Parse(test.input)
		if err != nil {
			t.Fatalf("Parse(%q): %v", test.input, err)
		}
		if parsed.Kind != KindPin || parsed.PinID != test.id {
			t.Fatalf("Parse(%q) = %#v", test.input, parsed)
		}
		want := "https://www.pinterest.com/pin/" + test.id + "/"
		if parsed.NormalizedURL != want {
			t.Fatalf("normalized URL = %q, want %q", parsed.NormalizedURL, want)
		}
	}
}

func TestClassifiesSupportedURLs(t *testing.T) {
	tests := []struct {
		input string
		kind  Kind
	}{
		{"https://pin.it/AbC123?source=share", KindShort},
		{"https://pinterest.com/savepinner/", KindProfile},
		{"https://pinterest.co.uk/savepinner/media-tools/", KindBoard},
		{"https://www.pinterest.com/ideas/space-wallpaper/926295399832/", KindIdeas},
	}
	for _, test := range tests {
		parsed, err := Parse(test.input)
		if err != nil {
			t.Fatalf("Parse(%q): %v", test.input, err)
		}
		if parsed.Kind != test.kind {
			t.Fatalf("Parse(%q).Kind = %q, want %q", test.input, parsed.Kind, test.kind)
		}
	}
}

func TestRejectsUnsafeAndUnsupportedURLs(t *testing.T) {
	tests := []struct {
		input string
		code  ErrorCode
	}{
		{"https://www.pinterest.com.evil.example/pin/123/", InvalidURL},
		{"http://www.pinterest.com/pin/123/", InvalidURL},
		{"https://user:pass@www.pinterest.com/pin/123/", InvalidURL},
		{"https://www.pinterest.com:8443/pin/123/", InvalidURL},
		{"https://www.pinterest.com/search/pins/?q=cats", UnsupportedURL},
		{"https://pin.it/a-", UnsupportedURL},
	}
	for _, test := range tests {
		_, err := Parse(test.input)
		if err == nil {
			t.Fatalf("Parse(%q) unexpectedly succeeded", test.input)
		}
		if got := ErrorCodeOf(err); got != test.code {
			t.Fatalf("Parse(%q) code = %q, want %q", test.input, got, test.code)
		}
		if IsPinterestURL(test.input) {
			t.Fatalf("IsPinterestURL(%q) = true", test.input)
		}
	}
}

func TestHelpersAndJSON(t *testing.T) {
	if !IsPinterestHost("PINTEREST.CO.UK") || IsPinterestHost("pinterest.co.uk.evil.example") {
		t.Fatal("exact host allow list failed")
	}
	normalized, err := Normalize("https://pinterest.co.uk/pin/123/?foo=bar#fragment")
	if err != nil || normalized != "https://www.pinterest.com/pin/123/" {
		t.Fatalf("Normalize() = %q, %v", normalized, err)
	}
	parsed, err := Parse("https://pin.it/AbC123")
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(parsed)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"kind":"short","original_url":"https://pin.it/AbC123","normalized_url":"https://pin.it/AbC123/","host":"pin.it","shortcode":"AbC123"}`
	if string(encoded) != want {
		t.Fatalf("JSON = %s, want %s", encoded, want)
	}
}
