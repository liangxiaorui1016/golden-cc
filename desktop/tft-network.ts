import type { StubRequest, StubResponse } from "nsh/test";
import {
  TFT_CHESS_URL,
  TFT_EQUIP_URL,
  TFT_HEX_URL,
  TFT_JOB_URL,
  TFT_LINEUP_URL,
  TFT_NEWS_DETAIL_URL,
  TFT_NEWS_LIST_URL,
  TFT_PROXY,
  TFT_RACE_URL,
  TFT_VERSIONCONFIG_URL,
  tftChessPayload,
  tftDetailData,
  tftEquipPayload,
  tftEquipRows,
  tftAugmentOverviewRows,
  tftAugmentOverviewZero,
  tftExplorerEmptyRows,
  tftExplorerRows,
  tftGroupData,
  tftHeroRows,
  tftHexPayload,
  tftJobPayload,
  tftLineupPayload,
  tftNewsDetailFallbackPayload,
  tftNewsDetailPayload,
  tftNewsListPayload,
  tftOverviewData,
  tftPositionData,
  tftRacePayload,
  tftRankRows,
  tftTraitRows,
  tftVersionConfigPayload,
} from "./tft-fixtures";

export interface TftProxyCall {
  alias: string;
  versionId: string;
  returnSource: unknown;
  params: Record<string, string>;
  headers: Record<string, string>;
}

type Route = StubResponse | ((request: StubRequest) => StubResponse | Promise<StubResponse>);

function compactDay(offsetDays = 0): string {
  const now = new Date();
  const shifted = new Date(now.getFullYear(), now.getMonth(), now.getDate() + offsetDays);
  const year = shifted.getFullYear();
  const month = String(shifted.getMonth() + 1).padStart(2, "0");
  const day = String(shifted.getDate()).padStart(2, "0");
  return `${year}${month}${day}`;
}

export function tftVersionsPayload(past = false): unknown {
  if (past) {
    return {
      result: 0,
      data: {
        list: [
          { version_id: "16.9.9999999", start_time: "2019120100", end_time: "2019123123" },
          { version_id: "18.1.1000000", start_time: "2020010100", end_time: "2020010123" },
        ],
      },
    };
  }
  const day = compactDay();
  return {
    result: 0,
    data: {
      list: [
        { version_id: "18.9.1111111", start_time: `${day}0000`, end_time: `${day}2359` },
        { version_id: "19.2.6202275", start_time: `${day}0000`, end_time: `${day}2359` },
      ],
    },
  };
}

function headerMap(headers: Record<string, string> | undefined): Record<string, string> {
  const out: Record<string, string> = {};
  for (const [name, value] of Object.entries(headers ?? {})) {
    out[name.toLowerCase()] = value;
  }
  return out;
}

export function tftProxyCalls(requests: readonly StubRequest[]): TftProxyCall[] {
  const calls: TftProxyCall[] = [];
  for (const request of requests) {
    if (request.url !== TFT_PROXY) continue;
    let body: Record<string, unknown> = {};
    try {
      body = JSON.parse(request.body ?? "{}") as Record<string, unknown>;
    } catch {
      body = {};
    }
    calls.push({
      alias: String(body["req_alias"] ?? ""),
      versionId: String(body["version_id"] ?? ""),
      returnSource: body["is_return_source"],
      params: (body["req_params"] ?? {}) as Record<string, string>,
      headers: headerMap(request.headers),
    });
  }
  return calls;
}

export function tftCallOf(requests: readonly StubRequest[], alias: string): TftProxyCall | null {
  return tftProxyCalls(requests).find((call) => call.alias === alias) ?? null;
}

export function tftUrlCalls(requests: readonly StubRequest[], prefix: string): StubRequest[] {
  return requests.filter((request) => request.url.startsWith(prefix));
}

export function urlQuery(url: string): Record<string, string> {
  const out: Record<string, string> = {};
  const index = url.indexOf("?");
  if (index < 0) return out;
  for (const pair of url.slice(index + 1).split("&")) {
    const cut = pair.indexOf("=");
    const key = cut < 0 ? pair : pair.slice(0, cut);
    const value = cut < 0 ? "" : pair.slice(cut + 1);
    out[decodeURIComponent(key)] = decodeURIComponent(value);
  }
  return out;
}

function proxyRoute(past: boolean): (request: StubRequest) => StubResponse {
  return (request: StubRequest): StubResponse => {
    let body: Record<string, unknown> = {};
    try {
      body = JSON.parse(request.body ?? "{}") as Record<string, unknown>;
    } catch {
      body = {};
    }
    const alias = String(body["req_alias"] ?? "");
    const params = (body["req_params"] ?? {}) as Record<string, unknown>;
    if (alias === "tft_recent_versions") return { body: tftVersionsPayload(past) };
    if (alias === "tft_lineup_rank") {
      const filters = String(params["filterOptions"] ?? "");
      if (filters.length === 0) return { body: { result: 0, data: tftRankRows } };
      if (filters.includes("DA_ZeroSample")) return { body: { result: 0, data: tftExplorerEmptyRows } };
      return { body: { result: 0, data: tftExplorerRows } };
    }
    if (alias === "tft_lineup_all_detail") return { body: { result: 0, data: tftDetailData } };
    if (alias === "tft_lineup_position") return { body: { result: 0, data: tftPositionData } };
    if (alias === "tft_hero_rank") return { body: { result: 0, data: tftHeroRows } };
    if (alias === "tft_equip_rank") return { body: { result: 0, data: tftEquipRows } };
    if (alias === "tft_trait_rank") return { body: { result: 0, data: tftTraitRows } };
    if (alias === "tft_match_overview") {
      const filters = String(params["filterOptions"] ?? "");
      if (filters.length === 0) return { body: { result: 0, data: tftOverviewData } };
      const match = /"key":"([^"]+)"/.exec(filters);
      const key = match ? match[1] : "";
      const picked = tftAugmentOverviewRows[key];
      return { body: { result: 0, data: picked ?? tftAugmentOverviewZero } };
    }
    if (alias === "tft_lineup_group_list") return { body: { result: 0, data: tftGroupData } };
    if (alias === "tft_augment_rank") return { body: { result: 101, msg: "白名单未放开" } };
    return { error: `未预置的 req_alias：${alias}` };
  };
}

function newsDetailRoute(request: StubRequest): StubResponse {
  const query = urlQuery(request.url);
  if (query["id"] === "sdesc") return { body: tftNewsDetailFallbackPayload };
  return { body: tftNewsDetailPayload };
}

function isoDayOf(date: Date): string {
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, "0");
  const day = String(date.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}

export function tftTrendDays(): string[] {
  const now = new Date();
  const days: string[] = [];
  for (let offset = 6; offset >= 0; offset -= 1) {
    days.push(isoDayOf(new Date(now.getFullYear(), now.getMonth(), now.getDate() - offset)));
  }
  return days;
}

export const TFT_TREND_OLD_VERSION = "17.2.2000000";
export const TFT_TREND_NEW_VERSION = "17.3.3000000";

export function tftTrendVersionsPayload(): unknown {
  const days = tftTrendDays();
  const compact = (day: string): string => day.replace(/-/g, "");
  return {
    result: 0,
    data: {
      list: [
        {
          version_id: TFT_TREND_OLD_VERSION,
          start_time: `${compact(days[0])}0000`,
          end_time: `${compact(days[3])}2359`,
        },
        {
          version_id: TFT_TREND_NEW_VERSION,
          start_time: `${compact(days[4])}0000`,
          end_time: `${compact(days[6])}2359`,
        },
      ],
    },
  };
}

const TFT_TREND_IDS = (((tftRankRows as Record<string, unknown>[])[0]["champion_content_id_num"] ??
  []) as string[]).slice();

interface TrendRowSpec {
  ids: string[];
  tag: string;
  pick: string;
  top4: number;
  avg: string;
  sample: number;
}

function trendRowOf(spec: TrendRowSpec): Record<string, unknown> {
  return {
    ...(tftRankRows as Record<string, unknown>[])[0],
    lineup_tag: spec.tag,
    champion_content_id_num: spec.ids,
    comp_s: String(spec.sample),
    comp_rate: spec.pick,
    avg_rank: spec.avg,
    top4_cnt: String(Math.round(spec.sample * spec.top4)),
    top1_cnt: String(Math.round(spec.sample * spec.top4 * 0.4)),
  };
}

export function tftTrendRowsOf(dayIndex: number): Record<string, unknown>[] {
  const head = dayIndex <= 2;
  const tail = dayIndex >= 4;
  const idsA = [...TFT_TREND_IDS];
  const idsB = [...TFT_TREND_IDS, "100101"];
  const idsC = [...TFT_TREND_IDS, "100102"];
  return [
    trendRowOf({
      ids: idsA,
      tag: "8级D牌",
      pick: tail ? "0.6" : head ? "0.512" : "0.55",
      top4: tail ? 0.56 : head ? 0.5 : 0.53,
      avg: tail ? "3.800" : head ? "4.000" : "3.900",
      sample: 1000,
    }),
    trendRowOf({ ids: idsA, tag: "8级D牌", pick: "0.123", top4: 0.3, avg: "4.900", sample: 90 }),
    trendRowOf({ ids: idsB, tag: "9级成型", pick: "0.111", top4: 0.3, avg: "4.900", sample: 90 }),
    trendRowOf({
      ids: idsB,
      tag: "9级成型",
      pick: tail ? "0.25" : head ? "0.305" : "0.28",
      top4: tail ? 0.55 : head ? 0.6 : 0.58,
      avg: tail ? "3.700" : head ? "3.500" : "3.600",
      sample: 1000,
    }),
    trendRowOf({ ids: idsC, tag: "快速上分", pick: "0.201", top4: 0.55, avg: "4.000", sample: 1000 }),
  ];
}

function trendProxyRoute(request: StubRequest): StubResponse {
  let body: Record<string, unknown> = {};
  try {
    body = JSON.parse(request.body ?? "{}") as Record<string, unknown>;
  } catch {
    body = {};
  }
  const alias = String(body["req_alias"] ?? "");
  const params = (body["req_params"] ?? {}) as Record<string, unknown>;
  if (alias === "tft_recent_versions") return { body: tftTrendVersionsPayload() };
  if (alias === "tft_lineup_rank") {
    const day = String(params["stime"] ?? "");
    const index = tftTrendDays().indexOf(day);
    return { body: { result: 0, data: index < 0 ? [] : tftTrendRowsOf(index) } };
  }
  if (alias === "tft_lineup_all_detail") return { body: { result: 0, data: tftDetailData } };
  if (alias === "tft_lineup_position") return { body: { result: 0, data: tftPositionData } };
  return { error: `未预置的 req_alias：${alias}` };
}

export function tftTrendNetwork(): Record<string, Route> {
  return { ...tftNetwork(), [`POST ${TFT_PROXY}`]: trendProxyRoute };
}

export function tftNetwork(options: { past?: boolean; extra?: Record<string, Route> } = {}): Record<string, Route> {
  const past = options.past === true;
  return {
    [`POST ${TFT_PROXY}`]: proxyRoute(past),
    [`GET ${TFT_CHESS_URL}`]: { body: tftChessPayload },
    [`GET ${TFT_EQUIP_URL}`]: { body: tftEquipPayload },
    [`GET ${TFT_HEX_URL}`]: { body: tftHexPayload },
    [`GET ${TFT_JOB_URL}`]: { body: tftJobPayload },
    [`GET ${TFT_RACE_URL}`]: { body: tftRacePayload },
    [`GET ${TFT_VERSIONCONFIG_URL}`]: { body: tftVersionConfigPayload },
    [`GET ${TFT_LINEUP_URL}`]: { body: tftLineupPayload },
    [`GET ${TFT_NEWS_LIST_URL}*`]: { body: tftNewsListPayload },
    [`GET ${TFT_NEWS_DETAIL_URL}*`]: newsDetailRoute,
    ...(options.extra ?? {}),
  };
}
