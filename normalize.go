package pinteresturl

import (
	"errors"
	"net/url"
	"strings"
)

const (
	canonicalHost = "www.pinterest.com"
	shortHost     = "pin.it"
	maxURLLength  = 2048
)

var countryHosts = map[string]struct{}{
	"pinterest.at": {}, "pinterest.be": {}, "pinterest.ca": {},
	"pinterest.ch": {}, "pinterest.cl": {}, "pinterest.co": {},
	"pinterest.co.kr": {}, "pinterest.co.nz": {}, "pinterest.co.uk": {},
	"pinterest.com.au": {}, "pinterest.com.br": {}, "pinterest.com.mx": {},
	"pinterest.com.pe": {}, "pinterest.com.tr": {}, "pinterest.cz": {},
	"pinterest.de": {}, "pinterest.dk": {}, "pinterest.es": {},
	"pinterest.fi": {}, "pinterest.fr": {}, "pinterest.gr": {},
	"pinterest.hu": {}, "pinterest.id": {}, "pinterest.ie": {},
	"pinterest.it": {}, "pinterest.jp": {}, "pinterest.nl": {},
	"pinterest.no": {}, "pinterest.ph": {}, "pinterest.pl": {},
	"pinterest.pt": {}, "pinterest.ro": {}, "pinterest.se": {},
	"pinterest.sk": {},
}

var regionalSubdomains = map[string]struct{}{
	"at": {}, "au": {}, "be": {}, "br": {}, "ca": {}, "ch": {},
	"cl": {}, "co": {}, "cz": {}, "de": {}, "dk": {}, "es": {},
	"fi": {}, "fr": {}, "gr": {}, "hu": {}, "id": {}, "ie": {},
	"it": {}, "jp": {}, "kr": {}, "mx": {}, "nl": {}, "no": {},
	"nz": {}, "pe": {}, "ph": {}, "pl": {}, "pt": {}, "ro": {},
	"se": {}, "sk": {}, "tr": {}, "uk": {},
}

var reservedFirstSegments = map[string]struct{}{
	"business": {}, "categories": {}, "explore": {}, "help": {},
	"ideas": {}, "login": {}, "logout": {}, "oauth": {}, "pin": {},
	"pin-builder": {}, "resource": {}, "search": {}, "settings": {},
	"signup": {}, "today": {}, "topics": {},
}

// Kind identifies a supported Pinterest URL class.
type Kind string

const (
	KindPin     Kind = "pin"
	KindShort   Kind = "short"
	KindProfile Kind = "profile"
	KindBoard   Kind = "board"
	KindIdeas   Kind = "ideas"
)

// ParsedURL contains a supported Pinterest URL and its canonical fields.
type ParsedURL struct {
	Kind          Kind   `json:"kind"`
	OriginalURL   string `json:"original_url"`
	NormalizedURL string `json:"normalized_url"`
	Host          string `json:"host"`
	PinID         string `json:"pin_id,omitempty"`
	Shortcode     string `json:"shortcode,omitempty"`
	Username      string `json:"username,omitempty"`
	BoardSlug     string `json:"board_slug,omitempty"`
	IdeaSlug      string `json:"idea_slug,omitempty"`
	IdeaID        string `json:"idea_id,omitempty"`
}

// ErrorCode is a stable, machine-readable error category.
type ErrorCode string

const (
	InvalidURL     ErrorCode = "INVALID_URL"
	UnsupportedURL ErrorCode = "UNSUPPORTED_URL"
)

// ParseError describes an invalid URL or an unsupported Pinterest path.
type ParseError struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
}

func (e *ParseError) Error() string { return e.Message }

// Parse classifies a supported Pinterest URL and returns canonical fields.
func Parse(input string) (ParsedURL, error) {
	original := strings.TrimSpace(input)
	if original == "" || len(original) > maxURLLength {
		return ParsedURL{}, invalid("URL is empty or too long")
	}

	parsed, err := url.Parse(original)
	if err != nil || parsed.Host == "" {
		return ParsedURL{}, invalid("URL could not be parsed")
	}
	if parsed.Scheme != "https" {
		return ParsedURL{}, invalid("only HTTPS URLs are supported")
	}
	if parsed.User != nil {
		return ParsedURL{}, invalid("credentials are not supported")
	}
	if port := parsed.Port(); port != "" && port != "443" {
		return ParsedURL{}, invalid("non-standard ports are not supported")
	}
	if parsed.RawPath != "" {
		return ParsedURL{}, invalid("encoded paths are not supported")
	}

	host := strings.ToLower(parsed.Hostname())
	segments := pathSegments(parsed.Path)
	if host == shortHost {
		return parseShort(original, segments)
	}
	if !IsPinterestHost(host) {
		return ParsedURL{}, invalid("host is not an allowed Pinterest domain")
	}

	if result, ok := parsePin(original, segments); ok {
		return result, nil
	}
	if result, ok := parseIdeas(original, segments); ok {
		return result, nil
	}
	return parseProfileOrBoard(original, segments)
}

// Normalize returns the canonical URL for a supported Pinterest URL.
func Normalize(input string) (string, error) {
	parsed, err := Parse(input)
	if err != nil {
		return "", err
	}
	return parsed.NormalizedURL, nil
}

// IsPinterestURL reports whether input is a supported Pinterest URL.
func IsPinterestURL(input string) bool {
	_, err := Parse(input)
	return err == nil
}

// IsPinterestHost reports whether host is an exact supported Pinterest host.
func IsPinterestHost(host string) bool {
	host = strings.ToLower(host)
	if host == "pinterest.com" || host == "www.pinterest.com" || host == "m.pinterest.com" {
		return true
	}
	if _, ok := countryHosts[host]; ok {
		return true
	}
	if root, ok := strings.CutPrefix(host, "www."); ok {
		if _, allowed := countryHosts[root]; allowed {
			return true
		}
	}
	if region, ok := strings.CutSuffix(host, ".pinterest.com"); ok {
		_, allowed := regionalSubdomains[region]
		return allowed
	}
	return false
}

// ErrorCodeOf returns the stable code for a parsing error.
func ErrorCodeOf(err error) ErrorCode {
	var parseErr *ParseError
	if errors.As(err, &parseErr) {
		return parseErr.Code
	}
	return InvalidURL
}

func parseShort(original string, segments []string) (ParsedURL, error) {
	if len(segments) != 1 || len(segments[0]) < 2 || !isASCIIAlphanumeric(segments[0]) {
		return ParsedURL{}, unsupported("unsupported pin.it path")
	}
	shortcode := segments[0]
	return ParsedURL{
		Kind:          KindShort,
		OriginalURL:   original,
		NormalizedURL: "https://" + shortHost + "/" + shortcode + "/",
		Host:          shortHost,
		Shortcode:     shortcode,
	}, nil
}

func parsePin(original string, segments []string) (ParsedURL, bool) {
	if (len(segments) != 2 && len(segments) != 3) || segments[0] != "pin" {
		return ParsedURL{}, false
	}
	pinID := segments[1]
	if !isNumericID(pinID) {
		separator := strings.LastIndex(segments[1], "--")
		if separator < 1 || !isSlug(segments[1]) {
			return ParsedURL{}, false
		}
		pinID = segments[1][separator+2:]
		if !isNumericID(pinID) {
			return ParsedURL{}, false
		}
	}
	if len(segments) == 3 && !isSlug(segments[2]) {
		return ParsedURL{}, false
	}
	return ParsedURL{
		Kind:          KindPin,
		OriginalURL:   original,
		NormalizedURL: "https://" + canonicalHost + "/pin/" + pinID + "/",
		Host:          canonicalHost,
		PinID:         pinID,
	}, true
}

func parseIdeas(original string, segments []string) (ParsedURL, bool) {
	if len(segments) != 3 || segments[0] != "ideas" || !isSlug(segments[1]) || !isNumericID(segments[2]) {
		return ParsedURL{}, false
	}
	return ParsedURL{
		Kind:          KindIdeas,
		OriginalURL:   original,
		NormalizedURL: "https://" + canonicalHost + "/ideas/" + segments[1] + "/" + segments[2] + "/",
		Host:          canonicalHost,
		IdeaSlug:      segments[1],
		IdeaID:        segments[2],
	}, true
}

func parseProfileOrBoard(original string, segments []string) (ParsedURL, error) {
	if len(segments) == 0 {
		return ParsedURL{}, unsupported("unsupported Pinterest path")
	}
	username := segments[0]
	if _, reserved := reservedFirstSegments[strings.ToLower(username)]; reserved {
		return ParsedURL{}, unsupported("unsupported Pinterest path")
	}
	if len(segments) == 1 && isUsername(username) {
		return ParsedURL{
			Kind: KindProfile, OriginalURL: original,
			NormalizedURL: "https://" + canonicalHost + "/" + username + "/",
			Host:          canonicalHost, Username: username,
		}, nil
	}
	if len(segments) == 2 && isUsername(username) && isSlug(segments[1]) {
		return ParsedURL{
			Kind: KindBoard, OriginalURL: original,
			NormalizedURL: "https://" + canonicalHost + "/" + username + "/" + segments[1] + "/",
			Host:          canonicalHost, Username: username, BoardSlug: segments[1],
		}, nil
	}
	return ParsedURL{}, unsupported("unsupported Pinterest path")
}

func pathSegments(path string) []string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	segments := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			segments = append(segments, part)
		}
	}
	return segments
}

func isNumericID(value string) bool {
	if value == "" || len(value) > 20 {
		return false
	}
	for _, character := range value {
		if character < '0' || character > '9' {
			return false
		}
	}
	return true
}

func isASCIIAlphanumeric(value string) bool {
	if value == "" {
		return false
	}
	for _, character := range value {
		if !isASCIIAlpha(character) && (character < '0' || character > '9') {
			return false
		}
	}
	return true
}

func isSlug(value string) bool {
	for index, character := range value {
		if index == 0 && !isASCIIAlpha(character) && (character < '0' || character > '9') {
			return false
		}
		if !isASCIIAlpha(character) && (character < '0' || character > '9') && character != '_' && character != '-' {
			return false
		}
	}
	return value != ""
}

func isUsername(value string) bool {
	for index, character := range value {
		if index == 0 && !isASCIIAlpha(character) && (character < '0' || character > '9') && character != '_' {
			return false
		}
		if !isASCIIAlpha(character) && (character < '0' || character > '9') && character != '_' && character != '.' && character != '-' {
			return false
		}
	}
	return value != ""
}

func isASCIIAlpha(character rune) bool {
	return character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z'
}

func invalid(message string) error {
	return &ParseError{Code: InvalidURL, Message: message}
}

func unsupported(message string) error {
	return &ParseError{Code: UnsupportedURL, Message: message}
}
