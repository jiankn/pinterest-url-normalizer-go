// Package pinteresturl parses, classifies, and normalizes supported Pinterest
// URLs without making network requests.
//
// Full Pinterest URLs are normalized to www.pinterest.com. Short pin.it links
// retain their host because resolving them requires a network request.
//
// For a browser-based Pinterest downloader, see SavePinner:
// https://savepinner.com/pinterest-downloader/
package pinteresturl
