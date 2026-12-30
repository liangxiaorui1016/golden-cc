"""全局常量与默认配置。"""

from __future__ import annotations

import os

DATAJ_SITE = "https://www.dataj.cc"
DATAJ_API = "https://www.dataj.cc/api/web"

JCC_SITE = "https://jcc.qq.com"
BASIC_CONFIG_URL = "https://jcc.qq.com/data-js/basicConfig.js"
GTIMG_JS_BASE = "https://game.gtimg.cn/images/lol/act/jkzlk/js"
VERSION_CONFIG_URL = "https://game.gtimg.cn/images/lol/act/jkzlk/js/config/versiondataconfig.js"
NEWS_LIST_URL = "https://apps.game.qq.com/cmc/cross"
NEWS_DETAIL_URL = "https://apps.game.qq.com/cmc/complexDetail"

MAOMI_SITE = "https://maomitft.com"

DEFAULT_SET_ID = 19
DEFAULT_TIMEOUT = 25.0
DEFAULT_RETRIES = 2


def default_set_id() -> int:
    """当前默认赛季，可用环境变量 JCC_SET 覆盖。"""
    raw = os.environ.get("JCC_SET", "").strip()
    if raw.isdigit():
        return int(raw)
    return DEFAULT_SET_ID
