# pinterest-url-normalizer-go

Parse, classify, and normalize Pinterest URLs in Go without making network requests.

[Go documentation](https://pkg.go.dev/github.com/jiankn/pinterest-url-normalizer-go) · [npm](https://www.npmjs.com/package/pinterest-url-normalizer) · [PyPI](https://pypi.org/project/pinterest-url-normalizer/) · [crates.io](https://crates.io/crates/pinterest-url-normalizer) · [Packagist](https://packagist.org/packages/savepinner/pinterest-url-normalizer)

After validating a public Pin URL, continue with the [Pinterest image downloader](https://savepinner.com) when you need the media versions Pinterest exposes for that Pin.

The package recognizes Pin, `pin.it`, profile, board, and Ideas URLs across Pinterest country domains. It uses an exact host allow list, rejects HTTP URLs and lookalike domains, and removes query parameters and fragments from normalized output.

## Install

```bash
go get github.com/jiankn/pinterest-url-normalizer-go@v0.1.1
```

## Library

```go
package main

import (
	"fmt"

	pinteresturl "github.com/jiankn/pinterest-url-normalizer-go"
)

func main() {
	parsed, err := pinteresturl.Parse(
		"https://de.pinterest.com/pin/987654321/?utm_source=share",
	)
	if err != nil {
		panic(err)
	}

	fmt.Println(parsed.PinID)         // 987654321
	fmt.Println(parsed.NormalizedURL) // https://www.pinterest.com/pin/987654321/
}
```

## CLI

```bash
go run ./cmd/pinterest-url-normalizer \
  "https://de.pinterest.com/pin/987654321/?utm_source=share" \
  "https://pin.it/AbC123"
```

Read one URL per line and emit JSON Lines:

```bash
printf '%s\n' 'https://www.pinterest.com/pin/123/' | \
  go run ./cmd/pinterest-url-normalizer --json
```

The process exits with status `1` when any input is invalid and status `2` for usage errors.

## Supported URLs

| Kind | Example |
| --- | --- |
| Pin | `https://www.pinterest.com/pin/123456789/` |
| Short | `https://pin.it/AbC123` |
| Profile | `https://www.pinterest.com/savepinner/` |
| Board | `https://www.pinterest.com/savepinner/media-tools/` |
| Ideas | `https://www.pinterest.com/ideas/space-wallpaper/926295399832/` |

`pin.it` links are classified and normalized but are not followed. Resolving them requires a network request and belongs in the consuming application.

## License

MIT
