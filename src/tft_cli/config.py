from __future__ import annotations

import os

DEFAULT_TIMEOUT = 25.0
DEFAULT_RETRIES = 2
DEFAULT_TTL = 3600
STATIC_TTL = 86400
MIN_INTERVAL = 1.0

USER_AGENT = (
    "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
    "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 tft-cli/0.1"
)

MLOL_PROXY_URL = "https://mlol.qt.qq.com/go/exploit/proxy"
MLOL_ORIGIN = "https://lol.qq.com"
MLOL_REFERER = "https://lol.qq.com/"

STATIC_BASE = "https://game.gtimg.cn/images/lol"
VERSIONCONFIG_URL = STATIC_BASE + "/tfth5lib/v1/versionconfig.json"
CHESS_URL = STATIC_BASE + "/act/img/tft/js/chess.js"
EQUIP_URL = STATIC_BASE + "/act/img/tft/js/equip.js"
HEX_URL = STATIC_BASE + "/act/img/tft/js/hex.js"
JOB_URL = STATIC_BASE + "/act/img/tft/js/job.js"
RACE_URL = STATIC_BASE + "/act/img/tft/js/race.js"

QUEUE_ID = "1100"
QUEUE_DEFAULT = '["1100"]'

TIER_PARTS = {
    "all": "255",
    "255": "255",
    "master": "0",
    "0": "0",
    "diamond": "1",
    "1": "1",
    "gold": "2",
    "plat": "2",
    "2": "2",
    "low": "3",
    "3": "3",
}

TIER_LABELS = {
    "255": "全部段位",
    "0": "大师+",
    "1": "钻石+",
    "2": "黄金铂金翡翠",
    "3": "黄金以下",
}

GROUP_LIMIT = 10


def min_interval() -> float:
    raw = os.environ.get("TFT_MIN_INTERVAL", "").strip()
    if not raw:
        return MIN_INTERVAL
    try:
        return max(0.0, float(raw))
    except ValueError:
        return MIN_INTERVAL
