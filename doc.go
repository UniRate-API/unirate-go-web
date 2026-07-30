// Package unirategoweb is the module root for unirate-go-web: ready-made
// HTTP handler adapters that expose the UniRate API (https://unirateapi.com)
// — free currency exchange rates, currency conversion, supported-currency
// listing, and VAT rates — through the three most popular Go web frameworks.
//
// The module has no exported symbols at its root; import one of the
// framework sub-packages instead:
//
//	github.com/UniRate-API/unirate-go-web/gin    // Gin adapter   (unirategin)
//	github.com/UniRate-API/unirate-go-web/echo   // Echo adapter  (unirateecho)
//	github.com/UniRate-API/unirate-go-web/fiber  // Fiber adapter (uniratefiber)
//
// Each sub-package offers a Register function that mounts four routes —
// /rate, /convert, /currencies, /vat — onto the framework's router, backed
// by a UniRate client. See each sub-package's docs for details.
//
// Metadata:
//
//	Version:     0.1.0
//	Author:      Unirate Team
//	License:     MIT
//	Repository:  https://github.com/UniRate-API/unirate-go-web
//	Keywords:    unirate, exchange-rates, currency, forex, vat, fintech,
//	             gin, echo, fiber
package unirategoweb
