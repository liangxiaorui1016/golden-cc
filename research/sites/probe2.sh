#!/usr/bin/env bash
UA='Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36'
fetch() {
  local out="research/sites/raw/$1/$2"
  local meta
  meta=$(curl -sL -m 30 --compressed -A "$UA" -H 'Accept-Language: zh-CN,zh;q=0.9' -D "$out.hdr" -o "$out.body" -w '%{http_code}|%{content_type}|%{size_download}|%{time_total}|%{url_effective}' "$3" 2>"$out.err") || true
  echo "$1/$2 => $meta"
}
fetch dataj sitemap.xml https://www.dataj.cc/sitemap.xml
fetch dataj comp_index https://www.dataj.cc/comp
fetch datatft sitemap.xml https://jcc.datatft.com/sitemap.xml
fetch datatft js_index https://jcc.datatft.com/assets/index-B8GpLuF-.js
fetch maomitft root https://maomitft.com/
fetch maomitft comp_index https://maomitft.com/jcc/comp/index.html
fetch maomitft augment_index https://maomitft.com/jcc/augment/index.html
fetch maomitft champion_index https://maomitft.com/jcc/champion/index.html
fetch maomitft item_index https://maomitft.com/jcc/item/index.html
fetch maomitft trait_index https://maomitft.com/jcc/trait/index.html
fetch maomitft updates_index https://maomitft.com/jcc/updates/index.html
fetch maomitft guide_index https://maomitft.com/jcc/guide/index.html
fetch maomitft about https://maomitft.com/about.html
fetch maomitft terms https://maomitft.com/terms.html
echo "=== goldenspatula verbose ==="
{ curl -svL -m 25 -A "$UA" -o /dev/null https://goldenspatula.fun/ ; } 2>&1 | tail -25
echo "--- www"; curl -sL -m 25 -A "$UA" -o /dev/null -w '%{http_code}|%{content_type}|%{size_download}|%{url_effective}\n' https://www.goldenspatula.fun/ || true
echo "--- http"; curl -sL -m 25 -A "$UA" -o /dev/null -w '%{http_code}|%{content_type}|%{size_download}|%{url_effective}\n' http://goldenspatula.fun/ || true
