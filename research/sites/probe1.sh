#!/usr/bin/env bash
UA='Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36'
fetch() { # $1=dir $2=name $3=url
  local out="research/sites/raw/$1/$2"
  local meta
  meta=$(curl -sL -m 25 --compressed -A "$UA" -H 'Accept-Language: zh-CN,zh;q=0.9' -D "$out.hdr" -o "$out.body" -w '%{http_code}|%{content_type}|%{size_download}|%{time_total}|%{url_effective}' "$3" 2>"$out.err") || true
  echo "$1/$2 => $meta"
}
fetch dataj robots.txt https://www.dataj.cc/robots.txt
fetch dataj home https://www.dataj.cc/
fetch datatft robots.txt https://jcc.datatft.com/robots.txt
fetch datatft home https://jcc.datatft.com/
fetch maomitft robots.txt https://maomitft.com/robots.txt
fetch maomitft home https://maomitft.com/jcc
fetch goldenspatula robots.txt https://goldenspatula.fun/robots.txt
fetch goldenspatula home https://goldenspatula.fun/
