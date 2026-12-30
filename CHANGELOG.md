# Changelog

What each release changed for you, newest first. Each line is a commit's summary, linked to its full description and diff.

## 2.1.1 - 2026-12-30

### Features

- Require internetdata v3.10.0: account calls, more crawlers, a %40 password kept unprinted ([`b1e68ce`](https://github.com/internetdata/sdk-go-gin/commit/b1e68ce964983e40de559beb46d26813851e34c0))

## 2.1.0 - 2026-12-29

### Features

- Require internetdata v3.9.0: addresses with a port, three more crawlers ([`924986a`](https://github.com/internetdata/sdk-go-gin/commit/924986a5bc251ca2a54303fcd7024f954e2d4964))

### Fixes

- Hide the API key when Options are printed ([`d78821d`](https://github.com/internetdata/sdk-go-gin/commit/d78821d79874b1d0db3d19de93ea5f858ef54620))

## 2.0.14 - 2026-12-28

### Features

- Require internetdata v3.8.0: proxy match, five more crawlers, safer redirects ([`406fa84`](https://github.com/internetdata/sdk-go-gin/commit/406fa8423f299cefd1a87af1a4e5870d8f7aae4d))

## 2.0.13 - 2026-12-27

### Fixes

- Require internetdata v3.7.1: four more crawlers' names, a silent zoned 404 and no @ path in errors ([`0e1a398`](https://github.com/internetdata/sdk-go-gin/commit/0e1a3985e17ed1b1a78e7ffc4c8b92babc54b34b))

## 2.0.12 - 2026-12-26

### Features

- Require internetdata v3.7.0: a wrong base URL is logged, and a crawler whose agent was withheld can be told apart ([`4b2dc37`](https://github.com/internetdata/sdk-go-gin/commit/4b2dc3730ba09bcc79cda649f81d2eeb30266b19))

## 2.0.11 - 2026-12-24

### Features

- Require internetdata v3.6.0: a refused key and a failed lookup are logged, and a long User-Agent no longer gets past a block ([`ff6703a`](https://github.com/internetdata/sdk-go-gin/commit/ff6703aa3df580e9a0bb791bdffb44d07d07a386))

### Fixes

- Over a Unix socket, SetTrustedProxies(nil) keeps a visitor's own address out of the lookup ([`6388c03`](https://github.com/internetdata/sdk-go-gin/commit/6388c0305d42632ba7d6bbb89b6b7787da3813d5))
- Require Gin 1.12.0, which reads every X-Forwarded-For line and trusts them over a Unix socket ([`445dad0`](https://github.com/internetdata/sdk-go-gin/commit/445dad037ad112de04da3e2b1e6de419623fcfdb))

## 2.0.10 - 2026-12-23

### Fixes

- DefaultIPSelector: take the socket peer where gin's ClientIP is empty ([`e12d76a`](https://github.com/internetdata/sdk-go-gin/commit/e12d76abe9952406b3eda111e3d4a1d85e942137))
- Require internetdata v3.5.2: a non-public client address is warned of once, and a term no answer can match is refused ([`bb47cd6`](https://github.com/internetdata/sdk-go-gin/commit/bb47cd67e2e6732cd175c1ac1f16c14cc75b61dc))

## 2.0.9 - 2026-12-21

### Fixes

- Require internetdata v3.5.1: a NaN bound is refused when built, and allowBots sends the User-Agent of 19 more named crawlers ([`73b485b`](https://github.com/internetdata/sdk-go-gin/commit/73b485b7c96776dcaf5fe7253d8fa6ca102233fe))

## 2.0.8 - 2026-12-16

### Features

- Require internetdata v3.5.0: is_place and place ([`d0170f7`](https://github.com/internetdata/sdk-go-gin/commit/d0170f75742f7a4bb01558ed405d2e7c253a9df6))

## 2.0.7 - 2026-12-11

### Fixes

- Require golang.org/x/net 0.64.0 and golang.org/x/crypto 0.60.0 ([`3fb3d96`](https://github.com/internetdata/sdk-go-gin/commit/3fb3d96d76bb7daffaddd6d121500bd96edfd47d))

## 2.0.6 - 2026-12-11

### Features

- Require internetdata v3.4.0: allowBots sends the User-Agent of 19 more named crawlers ([`c277364`](https://github.com/internetdata/sdk-go-gin/commit/c2773648c0e830aa05d22235a0dfc41b162ad898))

## 2.0.5 - 2026-12-08

### Fixes

- Require internetdata v3.3.1: allowBots sends the User-Agent of 36 more named crawlers ([`10ae50f`](https://github.com/internetdata/sdk-go-gin/commit/10ae50f8795abbbca130bf44926bf20adfcbad28))

## 2.0.4 - 2026-12-07

### Features

- Require internetdata v3.3.0: a spent quota's 429 is logged once a minute ([`14cecf7`](https://github.com/internetdata/sdk-go-gin/commit/14cecf72a3d330c04a9527b57cf8d15daaa4bc32))

## 2.0.3 - 2026-12-06

### Fixes

- Require internetdata v3.2.1: an empty Bound constrains nothing, and an OAuth list entry that is null is refused ([`a2aa845`](https://github.com/internetdata/sdk-go-gin/commit/a2aa845f375d3ba20ae6ec2bddda082ddaaca1cc))

## 2.0.2 - 2026-12-05

### Features

- Require internetdata v3.2.0: is_ispproxy and ispproxy ([`76bb2d1`](https://github.com/internetdata/sdk-go-gin/commit/76bb2d1e52b9f09e780ee8951cb7ee16e9228731))

### Fixes

- Read every X-Forwarded-For line as one list ([`8633b41`](https://github.com/internetdata/sdk-go-gin/commit/8633b4183549a94857b3ad2abd0ed83e1f872ac5))
- Docs: a free key answers the basics on its quota ([`6904c55`](https://github.com/internetdata/sdk-go-gin/commit/6904c557edd6501912e1da596d6514e58cf08d2c))

## 2.0.1 - 2026-12-03

### Features

- Require internetdata v3.1.0: reverse_ip, reverse_asn, reverse_ns, reverse_mx and a domain's company ([`77a4a2c`](https://github.com/internetdata/sdk-go-gin/commit/77a4a2c6117006e60edb216798f08950b1e5b6c9))

## 2.0.0 - 2026-11-29

### Breaking changes

- Require internetdata v3.0.0: a capped lookup fails open and is logged ([`3d36b29`](https://github.com/internetdata/sdk-go-gin/commit/3d36b29cf761774f9d50ca7ab3d2a29ab97fd206))
- Move to the /v2 module path, with the eight service flags, the AS's type, the company and the abuse contact reading nil when an answer leaves them out ([`3d36b29`](https://github.com/internetdata/sdk-go-gin/commit/3d36b29cf761774f9d50ca7ab3d2a29ab97fd206))

## 1.1.5 - 2026-11-29

### Features

- Require internetdata v2.21.0: an answer without company or abuse is read, each reading empty ([`bf19817`](https://github.com/internetdata/sdk-go-gin/commit/bf198175ad667dc7dca1339d4c31c36bc180540c))

### Fixes

- README: what a lookup without a key answers ([`b7d3c1c`](https://github.com/internetdata/sdk-go-gin/commit/b7d3c1cbe3e77c87f4d2330e9ac7663b83839a9c))

## 1.1.4 - 2026-11-28

### Fixes

- Require internetdata v2.20.1: a cache TTL under 100ns is refused instead of crashing ([`c81c9f6`](https://github.com/internetdata/sdk-go-gin/commit/c81c9f63348da407573a3ec2c4bb9617858f581d))

## 1.1.3 - 2026-11-28

### Features

- Require internetdata v2.20.0: AllowBots sends only a crawler's User-Agent, at most four an address ([`c90d5c9`](https://github.com/internetdata/sdk-go-gin/commit/c90d5c93cb3e35cb74d7f3dd23e1d685637ff807))

## 1.1.2 - 2026-11-26

### Features

- Require internetdata v2.19.0: a keyless answer without the bot, carrier, satellite and service flags ([`e4ee0ad`](https://github.com/internetdata/sdk-go-gin/commit/e4ee0ad4326e6efd00d63109d79695131294889b))

## 1.1.1 - 2026-11-26

### Fixes

- Require internetdata v2.18.1: a user agent refused on the AS and domain lookups ([`39ca3e1`](https://github.com/internetdata/sdk-go-gin/commit/39ca3e1d16d83ea416e42f00c1ce9dda6ada2e1b))

## 1.1.0 - 2026-11-25

### Features

- Require internetdata v2.18.0: a visitor's user agent, and AllowBots in the core ([`24191f2`](https://github.com/internetdata/sdk-go-gin/commit/24191f27efd1bb1e5eb5c9d18c0c0620251c9afc))
- AllowBots: send the visitor's user agent, and let a verified crawler through ([`5430a88`](https://github.com/internetdata/sdk-go-gin/commit/5430a88ebec05f2ee07bc3df97bc63319283afc4))

## 1.0.14 - 2026-11-24

### Features

- Require internetdata v2.17.0: a condition on a list member matches any element ([`83fa3dc`](https://github.com/internetdata/sdk-go-gin/commit/83fa3dcf828d665a29352a49ad0767f042a483c6))

## 1.0.13 - 2026-11-23

### Fixes

- Require internetdata v2.16.2, on spec 2026.11.22 ([`2d55c4d`](https://github.com/internetdata/sdk-go-gin/commit/2d55c4dd62dd6f3cbf9a8ab475a239dcc27c0e7f))

## 1.0.12 - 2026-11-23

### Fixes

- Require internetdata v2.16.1, which refuses an AS without its country or RPKI status ([`e28ffae`](https://github.com/internetdata/sdk-go-gin/commit/e28ffaecead74112b95c3f377c69f90d89577c9c))

## 1.0.11 - 2026-11-22

### Features

- Require internetdata v2.16.0, which reads is_bot and the bot row ([`a9a48a8`](https://github.com/internetdata/sdk-go-gin/commit/a9a48a851fd9b784263ba21f23182919bad813cd))
- README: a condition on is_bot, which works on every plan ([`b416066`](https://github.com/internetdata/sdk-go-gin/commit/b41606662974c65d0e3a956fd38c88e5a671d975))

## 1.0.10 - 2026-11-22

### Fixes

- Require golang.org/x/net 0.63.0 and golang.org/x/crypto 0.59.0 ([`50eaad2`](https://github.com/internetdata/sdk-go-gin/commit/50eaad2fbcd9b057efe2e626f3d9a9cce2d92e9a))

## 1.0.9 - 2026-11-20

### Fixes

- Say rate limit where the docs named a per-minute one ([`94eb880`](https://github.com/internetdata/sdk-go-gin/commit/94eb8802fe64ef7293738cdd93a349784d9b95c6))

## 1.0.8 - 2026-11-20

### Fixes

- Require internetdata v2.15.0: a paid domain answer's hosting, co-hosted domains, home page, redirects and backlinks ([`d5bb29b`](https://github.com/internetdata/sdk-go-gin/commit/d5bb29b83fc4c392d2e915782cba701a7645ce64))

## 1.0.7 - 2026-11-20

### Fixes

- Require internetdata v2.14.3: the spec re-pinned to 2026.11.20 ([`55925a5`](https://github.com/internetdata/sdk-go-gin/commit/55925a5fe1c33650aa8efa6fb6f4ccf332d98709))

## 1.0.6 - 2026-11-19

### Fixes

- Require internetdata v2.14.2: a reduced answer is cached a minute at most ([`b4b2e97`](https://github.com/internetdata/sdk-go-gin/commit/b4b2e97a19ea60aaa26af850b8f1a8e2cede39b6))

## 1.0.5 - 2026-11-18

### Fixes

- Require internetdata v2.14.1: the spec as republished ([`d6daeb3`](https://github.com/internetdata/sdk-go-gin/commit/d6daeb369005261d8102b15f6406b0cad9e0da5d))

## 1.0.4 - 2026-11-17

### Features

- Require internetdata v2.14.0: cap_reached on a paid answer past its overage cap ([`093e554`](https://github.com/internetdata/sdk-go-gin/commit/093e554a7c6351a279330547d78ff0be1069c9fc))

## 1.0.3 - 2026-11-16

### Features

- Require internetdata v2.13.0: an AS's rank, neighbors and hosted domains ([`e3579a3`](https://github.com/internetdata/sdk-go-gin/commit/e3579a38630b3c434810bb966ab64c7a34d01a95))

## 1.0.2 - 2026-11-15

### Features

- Require internetdata v2.12.0: hosted_domains lists its 10 most popular domains ([`4fea3ca`](https://github.com/internetdata/sdk-go-gin/commit/4fea3ca47ad7ea8cfcb572f474030e1e1d788aa0))

## 1.0.1 - 2026-11-14

### Fixes

- Require internetdata v2.11.1: a 403 can mean the key lacks the ip.lookup scope ([`fea9d88`](https://github.com/internetdata/sdk-go-gin/commit/fea9d8864db5d255a26d31b63a0baae2cd02150b))

## 1.0.0 - 2026-11-14

### Features

- Attach the visitor's InternetData record to every request's `gin.Context`, read with `FromContext`: the location, the network and the company behind the address, and the anonymity and hosting flags your plan serves ([`c8d1e3c`](https://github.com/internetdata/sdk-go-gin/commit/c8d1e3c5d538d4d26f09b36aa126d93a36650c58))
- Refuse a request with a `BlockCondition` written in the shape of a result, by country, network type, anonymity or any other member, with 403 or an `OnBlocked` of your own ([`c8d1e3c`](https://github.com/internetdata/sdk-go-gin/commit/c8d1e3c5d538d4d26f09b36aa126d93a36650c58))
- Choose where the client address comes from: gin's own `ClientIP` by default, `XFFIPSelector`, `HeaderIPSelector` for a header your edge writes, or a function of your own ([`c8d1e3c`](https://github.com/internetdata/sdk-go-gin/commit/c8d1e3c5d538d4d26f09b36aa126d93a36650c58))
- Fail open on any lookup failure unless `FailClosed` is set, with a 2500 ms bound, no retry and a cache per middleware by default ([`c8d1e3c`](https://github.com/internetdata/sdk-go-gin/commit/c8d1e3c5d538d4d26f09b36aa126d93a36650c58))
