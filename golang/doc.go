// Package bunnycdn is a thin, typed client for the Bunny CDN (bunny.net) REST APIs.
//
// There is one client per API, each with its own credential: [CoreClient], [StorageClient],
// [ShieldClient], [LoggingClient] and [PartnerClient]. Methods map 1:1 to Bunny endpoints.
// Request and response types are generated from Bunny's OpenAPI specs into the packages under
// models/. Every scalar field is a pointer: nil means "absent" in a response and "leave
// unchanged" in a request. Set one with new, as in new("example").
//
// Failed calls return an [*APIError] or a [*ConnectionError].
package bunnycdn
