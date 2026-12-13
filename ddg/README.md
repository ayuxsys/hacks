## DDG - DuckDuckGo Scraper

```console
$ ddg -h
Usage: ddg [flags]
  -d, --delay int                   delay timeout in seconds to wait for while multiple scraping queries (default 5)
  -i, --hide-browser[=true|false]   hide browser GUI while scraping (leads to captcha err better use 'xvfb')
  -j, --json[=true|false]           enable jsonl output
  -l, --list string                 file containing a list of queries to search
  -m, --md[=true|false]             enable markdown output
  -o, --output string               path to the output file (note: can only use one output mode at a time)
  -q, --query string                query to search
  -r, --random string               use random delay between requests in seconds (min,max)
  -v, --verbose[=true|false]        enable verbose logging

$ ddg -q "coffee" -m
## coffee
- [Coffee - Wikipedia](https://en.wikipedia.org/wiki/Coffee)
- [Coffee | Origin, Types, Uses, History, & Facts | Britannica](https://www.britannica.com/topic/coffee)
- [Amazon.com: Coffee](https://www.amazon.com/coffee/s?k=coffee)
- [History of coffee - Wikipedia](https://en.wikipedia.org/wiki/History_of_coffee)
- [THE 10 BEST Cafés in New Delhi (Updated 2026) - Tripadvisor](https://www.tripadvisor.in/Restaurants-g304551-c8-New_Delhi_National_Capital_Territory_of_Delhi.html)
- [The Best Coffee Shops in Delhi - Time Out](https://www.timeout.com/delhi/restaurants/the-best-coffee-shops-in-delhi)
- [What is coffee? - NCA - About Coffee](https://www.aboutcoffee.org/origins/what-is-coffee/)
- [Buy Freshly Roasted Coffee Beans | Blue Tokai Coffee Roasters](https://bluetokaicoffee.com/)
- [9 Health Benefits of Coffee: What the Science Says](https://www.healthline.com/nutrition/top-evidence-based-health-benefits-of-coffee)
- [Home | Coffee - facts, data and global perspective | FAO](https://www.fao.org/coffee/en/)
```
