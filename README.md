# com-crawler

Crawls men's products from **adidas Japan** and exports one clean spreadsheet: details, sizes, the full size chart, coordinated items, ratings and reviews.

Written in Go with clean architecture, tested, resumable, and polite to the site.

## Quick start

```sh
make test     # all tests, with the race detector
make run      # crawl 250 products → output/adidas_men.xlsx
```

Requires Go 1.26+ and Google Chrome. Stop it any time with Ctrl-C; the next run picks up where it left off.

## What you get

One `.xlsx` file, with every sheet linked by `product_id`:

| Sheet | Contains |
|---|---|
| **Products** | URL, name, category, breadcrumb, price, sizes, size sense, description, special features with descriptions, keywords, rating, review count, recommended % |
| **SizeChart** | every measurement for every size, in the original order |
| **RatingAspects** | fit, length, quality, comfort, e.g. `2.6 / 5` |
| **Reviews** | date, rating, title, text, reviewer ID |
| **Coordinates** | items suggested to wear with the product |
| **Images** | all product image URLs |

## How it works

I started in the browser's network tab and found the JSON APIs the site itself uses. The crawler reads those instead of scraping HTML, so there are no fragile selectors and no parsing prices out of Japanese text.

The redesign dropped two things from the old product page: the keyword tag cloud and the technology panel. Keywords now come from the product's own attributes (category, type, sport, brand, technology, colour). Each technology's description is the sentence in the product copy that introduces it, for example `クライマクール: 汗を吸収・発散させる…`.

```
cmd/crawler            entry point
internal/
  domain               entities, no dependencies
  usecase              crawl logic and the interfaces it needs
  adapter/
    adidas             adidas.jp APIs → domain
    browser            real Chrome session, rate limit, retries
    checkpoint         resume file
    xlsx               spreadsheet export
```

Dependencies point inward only. To support another shop, add one adapter that implements `List` and `Product`. Nothing else changes.

**Key decisions**
- **Never lose a product over a missing extra.** If the size chart or reviews are missing, the product is still kept and the reason goes in a `notes` column.
- **Stop on a block, don't push.** If the site refuses, the crawl stops cleanly and exports what it has.
- **No overshooting.** Workers fetch in parallel. One goroutine owns the results and decides when to stop.
- **Resumable.** Each product is saved the moment it's collected.
- **Polite.** About one request per second, with backoff on errors.

## Known limitation

`shop.adidas.jp` now redirects to `www.adidas.jp`, which uses Akamai bot protection and rejects automated browsers (403). I chose not to bypass it, because hiding automation defeats a protection the site owner put there on purpose. The crawler detects the block, stops, and keeps everything collected so far.

## Options

```sh
./bin/crawler -n 300 -max-reviews 20     # more products, fewer reviews each
./bin/crawler -export-only               # rebuild the spreadsheet from saved data
./bin/crawler -h                         # all flags
```
