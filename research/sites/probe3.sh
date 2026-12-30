#!/usr/bin/env bash
UA='Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36'
fetch() {
  local out="research/sites/raw/$1/$2"
  local meta
  meta=$(curl -sL -m 30 --compressed -A "$UA" -H 'Accept-Language: zh-CN,zh;q=0.9' -D "$out.hdr" -o "$out.body" -w '%{http_code}|%{content_type}|%{size_download}|%{time_total}|%{url_effective}' "$3" 2>"$out.err") || true
  echo "$1/$2 => $meta"
}
for a in loadData-D7a36nx7.js index-BKKwtcTK.js startup-BfeQIo-L.js platformUtil-BYpjk2Cf.js embeddedRankTier-Bf_9Cj_3.js bootstrap-DdhBBeT1.js; do
  fetch datatft "chunk_${a%.js}" "https://jcc.datatft.com/assets/$a"
done
fetch dataj comp_detail_150 https://www.dataj.cc/comp/150
fetch dataj hero https://www.dataj.cc/hero
fetch dataj equip https://www.dataj.cc/equip
fetch dataj hex https://www.dataj.cc/hex
fetch dataj explorer https://www.dataj.cc/explorer
fetch dataj three_star https://www.dataj.cc/three-star-hero
fetch maomitft comp_detail_sona https://maomitft.com/jcc/comp/sona-smeech-leona-210d7bc3.html
fetch maomitft augment_detail https://maomitft.com/jcc/augment/34time1.html
fetch maomitft jcc_index https://maomitft.com/jcc/index.html
fetch maomitft jcc_app_js https://maomitft.com/jcc_app.js
