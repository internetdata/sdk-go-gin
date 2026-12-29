# [<img src="https://s3.internetdata.io/internetdata-public/brand/mark.svg" alt="InternetData" height="28"/>](https://internetdata.io/?utm_source=readme&utm_medium=referral&utm_campaign=sdk-go-gin) InternetData Gin Middleware

[![Go Reference](https://pkg.go.dev/badge/github.com/internetdata/sdk-go-gin/v2.svg)](https://pkg.go.dev/github.com/internetdata/sdk-go-gin/v2)
[![license](https://img.shields.io/github/license/internetdata/sdk-go-gin.svg)](LICENSE)

The official [Gin](https://gin-gonic.com) middleware for the [InternetData](https://internetdata.io/?utm_source=readme&utm_medium=referral&utm_campaign=sdk-go-gin) API.

It looks up the visitor behind each request, where they are, which network they come from and whether it's a VPN, a proxy, Tor or a hosting server, and puts the answer on the context. Blocking is opt-in.

For anything that takes a `func(http.Handler) http.Handler`, the standard library, chi, gorilla/mux or echo, use [sdk-go-nethttp](https://github.com/internetdata/sdk-go-nethttp) instead.

## Getting Started

```bash
go get github.com/internetdata/sdk-go-gin/v2
```

Requires Go 1.26 or newer.

**Start with a free API key**, no card needed: create one in the [console](https://app.internetdata.io/?utm_source=readme&utm_medium=referral&utm_campaign=sdk-go-gin) and pass it as `APIKey`. A free key answers the basics on its organization's quota: the Tor, relay and anycast flags, the hostname, `location` to the country and `asn` without its `type`. Past the quota, each lookup fails with `quota_exceeded` until the quota resets, and the request is let through unless you set `FailClosed` ([below](#when-your-quota-is-spent)). A paid plan answers more, the company and its abuse contact, the VPN and proxy flags, hosting, CDN, bots, the carrier, satellite and service flags, the place an address serves and the city among them, at the volume you need ([pricing](https://internetdata.io/pricing?utm_source=readme&utm_medium=referral&utm_campaign=sdk-go-gin)).

```go
package main

import (
    "net/http"
    "os"

    "github.com/gin-gonic/gin"
    internetdatagin "github.com/internetdata/sdk-go-gin/v2"
    "github.com/internetdata/sdk-go/v3/middleware"
)

func main() {
    r := gin.Default()

    // See "Where the client address comes from" below. Gin trusts every peer
    // until you narrow this.
    r.SetTrustedProxies([]string{"10.0.0.0/8"})

    r.Use(internetdatagin.Must(internetdatagin.Options{
        Options: middleware.Options[*gin.Context]{
            APIKey: os.Getenv("INTERNETDATA_API_KEY"),
        },
    }))

    r.GET("/", func(c *gin.Context) {
        lookup := internetdatagin.FromContext(c)
        if lookup.Result != nil {
            c.String(http.StatusOK, "Hello, visitor from %s", lookup.Result.Location.CountryName)
            return
        }
        c.String(http.StatusOK, "Hello")
    })

    r.Run(":8080")
}
```

By default nothing is blocked. Every request gets a `Lookup` on its `gin.Context` and your own code decides what it means: a currency to show, a sign-up to review, a page to keep from some countries.

`Must` panics on a misconfiguration, which suits a package-level variable. `New` returns the error instead.

## Blocking

Set a `BlockCondition` and a matching request is answered with `403` and never reaches your handlers.

```go
Options: middleware.Options[*gin.Context]{
    APIKey: os.Getenv("INTERNETDATA_API_KEY"),
    BlockCondition: middleware.Conditions{
        {"location": middleware.BlockCondition{"country": internetdatagin.AnyOf("CU", "IR", "KP")}},
    },
},
```

A condition is written in the shape of a result, keyed by the same names the API uses, and only the members you name are considered, so it can refuse on anything in the answer. The country and `is_anycast` work on a free key; the rest need a paid plan that includes them:

```go
// the network's type
middleware.Conditions{{"asn": middleware.BlockCondition{"type": "education"}}}

// anycast and satellite space: a list is OR
middleware.Conditions{{"is_anycast": true}, {"is_satellite": true}}

// crawlers, monitors and scanners
middleware.Conditions{{"is_bot": true}}

// an address that serves a place, such as an airport
middleware.Conditions{{"is_place": true, "place": middleware.BlockCondition{"category": "airport"}}}

// anonymity
middleware.Conditions{{"is_vpn": true}, {"is_tor": true}}

// one provider
middleware.Conditions{{"is_vpn": true, "vpn": middleware.BlockCondition{"provider": "nordvpn"}}}

// a numeric threshold
middleware.Conditions{{"dcproxy": middleware.BlockCondition{"hits": internetdatagin.Gte(5)}}}
```

Values are matched by equality, strings without regard to case. `AnyOf` means any-of, and so does a slice. A value no answer could match, a bound written as a plain map among them, is refused when the middleware is built. `Gte`, `Gt`, `Lte` and `Lt` compare numbers and chain into a range (`Gte(5).Lt(100)`); every bound you give must hold. Against a member the answer holds as a list (`web`'s rows, `pubproxy.protocols`), a value matches when any one element does. Members set to `false`, `nil` or an empty list are ignored, so a condition states the signals you act on; one that constrains nothing would match every request, and is refused when the middleware is built rather than silently blocking all your traffic.

### Residential proxies, hosting and iPhones

Think twice before refusing residential proxies or hosting in a condition: the rule also refuses people on iCloud Private Relay, Apple's service for iPhone and Mac users, whose addresses are often seen as both. A condition can't say "unless", so write the rule in your handler, where you can let a relay through first:

```go
r.POST("/signup", func(c *gin.Context) {
    lookup := internetdatagin.FromContext(c)
    if lookup != nil && lookup.Result != nil && !lookup.Result.IsRelay {
        if internetdata.BoolValue(lookup.Result.IsResproxy) || internetdata.BoolValue(lookup.Result.IsHosting) {
            c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "access denied"})
            return
        }
    }
    c.Status(http.StatusCreated)
})
```

`internetdata` there is `github.com/internetdata/sdk-go/v3`.

### Let a verified crawler through

`AllowBots` sends a request's own `User-Agent` header with its lookup when it names a crawler, and a request whose answer verifies that agent, Googlebot from one of Google's own addresses, is never refused, whatever the condition matches. The answer is still on the context, its verdict in `lookup.Result.UserAgent`:

```go
Options: middleware.Options[*gin.Context]{
    APIKey:         os.Getenv("INTERNETDATA_API_KEY"),
    BlockCondition: middleware.Conditions{{"is_bot": true}},
    AllowBots:      true,
},
```

The verdict needs a paid plan that includes it: a key on any other plan is never answered one, lets no crawler through, and the middleware warns once. With `AllowBots` on, a condition can refuse a crawler forging its agent: `middleware.Conditions{{"user_agent": middleware.BlockCondition{"verdict": "spoofed"}}}`. It is off by default; off, no agent is sent, and the cache holds one answer per address rather than one per address and agent. Any other agent, or none, is not sent, since its verdict could only be `not_bot`. One address is looked up with at most four crawler agents an hour: past those its lookup sends none, and a request passes as a crawler only where the answer's `Bot.Verified` is true.

`lookup.AgentWithheld` is `true` where a crawler's agent was not sent: past those four, or because its name came after the 1,024 bytes an agent is cut to (a header over 16 KB counts too, unread past the cut). No verdict comes back for such a request, so a condition on the verdict cannot match it. To refuse a forged crawler there too, add this after the middleware's `r.Use`:

```go
r.Use(func(c *gin.Context) {
    lookup := internetdatagin.FromContext(c)
    if lookup != nil && lookup.AgentWithheld && lookup.Result != nil &&
        lookup.Result.Bot != nil && !internetdata.BoolValue(lookup.Result.Bot.Verified) {
        c.AbortWithStatus(http.StatusForbidden)
        return
    }
    c.Next()
})
```

It refuses only where the answer has `bot` and `bot` doesn't verify the address. A plan without `bot` has nothing to check such a request against, so the sample lets it through, forged ones included: refusing there would turn real crawlers away too.

`internetdata` there is `github.com/internetdata/sdk-go/v3`.

Replace the refusal with `OnBlocked`:

```go
OnBlocked: func(c *gin.Context, lookup *middleware.Lookup) {
    c.AbortWithStatusJSON(http.StatusUnavailableForLegalReasons, gin.H{"error": "not available in your country"})
},
```

**Abort, do not merely write.** Gin runs the rest of the chain unless the context is aborted, so a refusal that only writes is followed by your handler answering the same request.

## Where the client address comes from

This is the setting that decides whether any of the above works, and it is the one thing only you can get right.

By default the middleware uses gin's own `c.ClientIP()`, or `c.RemoteIP()` where that is empty, as it is for a peer with an IPv6 zone (`fe80::1%eth0`), and **gin's default is to trust every peer**. `ClientIP` walks `X-Forwarded-For` for addresses it trusts, and out of the box it trusts all of them, so a visitor who sets that header themselves is believed: they choose their own country and network, and a condition you wrote refuses whoever they claim to be. This is measured, not assumed: the test suite asserts it, so if gin ever changes the default this README goes red with it.

The fix is gin's own setting, naming the proxies actually in front of you:

```go
r.SetTrustedProxies([]string{"10.0.0.0/8"})  // or nil, if nothing is in front
```

A proxy you trust has to write `X-Forwarded-For` itself, adding the address it saw. One that passes the header on as it came lets the visitor name the address.

Some proxies, Azure's gateways among them, write a visitor's address with its port, `45.83.91.1:51234`. The middleware reads an address without its port, but gin's `ClientIP` does not read an `X-Forwarded-For` header written so: it answers `X-Real-IP`, which a visitor can write, or the proxy's own address. Behind such a proxy use `XFFIPSelector(1)`, below. It reads the header from every connection, whatever your proxy settings, so let only your proxy reach the app.

With no proxy in front, `SetTrustedProxies(nil)` makes `ClientIP` the socket peer. Over a Unix socket (`RunUnix`), gin reads the forwarding headers of every connection whatever you trust, and `SetTrustedProxies` only picks the entry it takes: the default trusts them all and takes the left-most, which the visitor writes. Call `SetTrustedProxies(nil)` there to take the right-most, the one your proxy adds, or name the other proxies in front of it. gin reads no forwarding header from a proxy that connects from an address with an IPv6 zone, whatever you trust, so behind one of those use `XFFIPSelector` or `HeaderIPSelector`, below.

For an edge that writes the address into its own header, name the header:

```go
IPSelector: internetdatagin.HeaderIPSelector("CF-Connecting-IP"),  // or True-Client-IP
```

That header is read from every connection, whatever your proxy settings, so name it only when your edge is the one way in: let only its published address ranges reach the app, or have your own proxy drop the header from every other connection. Otherwise a visitor who reaches the app directly picks the address that gets looked up.

`XFFIPSelector(0)` reads the left-most `X-Forwarded-For` entry. Be aware that the left-most entry is whatever the caller sent, because proxies append to that header, so it's only trustworthy when an edge you control overwrites it. If you know how many proxies sit in front, count from the right instead: `XFFIPSelector(1)` is the address your nearest proxy saw.

Anything else, pass your own function. It receives the request and returns an address:

```go
IPSelector: func(c *gin.Context) string { return c.GetHeader("X-Real-IP") },
```

If the address resolves to a private one, the middleware says so once through its logger. That is expected on localhost and is the signal to fix your configuration anywhere else.

## When a lookup fails

The request is let through, and the reason is on `Lookup.Err`. Our outage should not become yours, so a network failure, a rate limit or a rejected key all fail open.

The middleware says so through its `Logger`, naming the kind of failure and nothing of the visitor's: a refused key (`unauthorized`, `forbidden`) at error level, and a network failure, a server error or a rate limit as a warning, each at most once a minute. A lookup answered with a `404` is logged at error level too, within the refused key's minute: `BaseURL` is not the lookup API, so nobody is being checked. Built with no API key, and no client of yours, it warns once, since your visitors are then looked up on your own server's small quota.

To see each failed request yourself, read its error:

```go
lookup := internetdatagin.FromContext(c)
if lookup.Err != nil {
    slog.Warn("internetdata unavailable", "err", lookup.Err)
}
```

Set `FailClosed: true` to block instead. Private addresses are answered locally and never fail, so this will not lock you out in development.

## When your quota is spent

A key past its organization's quota is refused with a `429`, and with no key so is an address past its own quota. The SDK raises it as `quota_exceeded`: it lasts until the quota resets, so it is never retried. It is a failed lookup like any other: the request is let through with no answer attached, or refused under `FailClosed`, and `Lookup.Err` carries the error:

```go
lookup := internetdatagin.FromContext(c)
var apiErr *internetdata.Error
if errors.As(lookup.Err, &apiErr) && apiErr.Kind == internetdata.KindQuotaExceeded {
    slog.Warn("quota spent", "err", apiErr)
}
```

A spent quota's `429` is that `quota_exceeded`, and the middleware logs it at error level, at most once a minute per middleware. An answer whose `cap_reached` is `true` (none is today) raises a `*internetdata.CappedError[internetdata.Result]`, kind `quota_exceeded`, with the answer as its `Result`, and is logged the same.

`internetdata` there is `github.com/internetdata/sdk-go/v3`.

## Cost and latency

Answers are cached per middleware for an hour, so a returning visitor costs nothing, and private addresses never leave the process. A cache miss is one request to our API, bounded at 2500 ms by default and not retried: on a request path, failing open quickly beats holding a visitor while we try again. Change either with `Timeout` and `Retries` in the options, not on a client: the middleware sets both on every lookup it makes. The cache is sized on a client you build yourself (`internetdata.WithCache`) and pass as `Client`.

Use it on the route group that matters rather than on the whole engine, or skip what you do not care about:

```go
Skip: func(c *gin.Context) bool { return strings.HasPrefix(c.Request.URL.Path, "/static") },
```

If you already hold an `internetdata.Client`, pass it as `Client` and the middleware will share it rather than building a second cache.

Beyond a few million distinct visitors a day, stop calling the API per request: look addresses up locally in [our databases](https://internetdata.io/databases?utm_source=readme&utm_medium=referral&utm_campaign=sdk-go-gin) instead.

## Absent is not false

The basics, which a free key gets, leave out `IsVpn`, `IsHosting`, `IsCdn` and the five proxy flags, the detail behind them, the company, the abuse contact, and the paid members inside `Location` and `Asn`, such as `Location.City`. A field your plan does not include is a nil pointer, which means "not in this answer" rather than "checked, and no", the eight service flags (`IsBot`, `IsCarrier`, `IsSatellite`, `IsSSH`, `IsSMTP`, `IsWeb`, `IsDNSResolver` and `IsBittorrent`), `Asn.Type`, `Company`, `Abuse`, `IsPlace` and `Place` included: each is `nil` when the answer leaves it out, never `false`, `""` or an empty struct.

```go
internetdata.BoolValue(lookup.Result.IsVpn)  // when you only want the flag
```

A `BlockCondition` naming a member your plan does not serve, `location.city` in the basics included, or a term inside `company` or `abuse`, which it reports as `company` or `abuse`, can never match, so the middleware warns once instead of failing silently. Set `OnMissingField: middleware.MissingFieldError` to make it an error.

## Other Libraries

There are official InternetData client libraries available for many languages including PHP, Python, Go, Java, and Ruby. See our GitHub at https://github.com/internetdata for more.

## About InternetData

Geolocation, anonymity, ownership, network, service and domain data for any IP address, AS or domain, by API or as databases you download.

[<picture><source media="(prefers-color-scheme: dark)" srcset="https://s3.internetdata.io/internetdata-public/brand/logo-dark.svg"><img src="https://s3.internetdata.io/internetdata-public/brand/logo.svg" alt="InternetData" height="40"/></picture>](https://internetdata.io/?utm_source=readme&utm_medium=referral&utm_campaign=sdk-go-gin)

## License

This project is licensed under the [MIT License](LICENSE).
