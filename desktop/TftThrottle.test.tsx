import { expect, test, type StubRequest, type StubResponse } from "nsh/test";
import { network } from "./test-fixtures";
import { tftNetwork } from "./tft-network";
import { TFT_ALIAS, tftCompDetail, tftCompPosition, tftHeroStats } from "./src/data/tft";
import { fetchStats } from "./src/data/dataj";
import { platformCompDetail, platformCompPosition, isSupported } from "./src/data/platform";
import { setPlatform } from "./src/store";

const PARAMS = {
  champions: "100593,100602,100611,100616,100620,100623,100639,100646,100654",
  mainTraits: "10560,4;10534,3",
  carry: "100602",
  minors: "10516,2;10518,2",
};

const PARAMS_KEY = `${PARAMS.champions}|${PARAMS.mainTraits}|${PARAMS.carry}|${PARAMS.minors}`;

const PARAMS_B = { ...PARAMS, champions: `${PARAMS.champions},100101` };
const PARAMS_C = { ...PARAMS, champions: `${PARAMS.champions},100102` };

type Route = StubResponse | ((request: StubRequest) => StubResponse | Promise<StubResponse>);

interface ThrottleProbe {
  sleeps: number[];
  restore: () => void;
}

function probeThrottle(): ThrottleProbe {
  const sleeps: number[] = [];
  const realSetTimeout = setTimeout;
  globalThis.setTimeout = ((handler: () => void, timeout?: number) => {
    const delay = Number(timeout ?? 0);
    if (delay <= 0 || delay > 5000) return realSetTimeout(handler, delay);
    sleeps.push(delay);
    return realSetTimeout(handler, 0);
  }) as typeof setTimeout;
  return {
    sleeps,
    restore: () => {
      globalThis.setTimeout = realSetTimeout;
    },
  };
}

function routeOf(routes: Record<string, Route>, method: string, url: string): Route | null {
  const exact = routes[`${method} ${url}`];
  if (exact) return exact;
  for (const [key, route] of Object.entries(routes)) {
    const cut = key.indexOf(" ");
    const keyMethod = key.slice(0, cut);
    const pattern = key.slice(cut + 1);
    if (keyMethod !== method) continue;
    if (!pattern.endsWith("*")) continue;
    if (url.startsWith(pattern.slice(0, -1))) return route;
  }
  return null;
}

async function answerOf(route: Route, request: StubRequest): Promise<Response> {
  const answer = typeof route === "function" ? await route(request) : route;
  if (answer.error) throw new Error(answer.error);
  const body = answer.body;
  const text = body === undefined || body === null ? "" : typeof body === "string" ? body : JSON.stringify(body);
  const headers: Record<string, string> = {
    "content-type": typeof body === "string" ? "text/html; charset=utf-8" : "application/json",
    ...(answer.headers ?? {}),
  };
  return new Response(text, { status: answer.status ?? 200, headers });
}

function stubFetch(): { requests: StubRequest[]; restore: () => void } {
  const routes: Record<string, Route> = { ...network, ...tftNetwork() };
  const requests: StubRequest[] = [];
  const realFetch = fetch;
  globalThis.fetch = (async (input: string | URL | Request, init?: RequestInit) => {
    const url = typeof input === "string" ? input : input instanceof URL ? input.toString() : input.url;
    const method = String(init?.method ?? "GET").toUpperCase();
    const body = typeof init?.body === "string" ? init.body : null;
    const request: StubRequest = { method, url, headers: {}, body };
    requests.push(request);
    const route = routeOf(routes, method, url);
    if (!route) throw new Error(`未预置的请求：${method} ${url}`);
    return answerOf(route, request);
  }) as typeof fetch;
  return {
    requests,
    restore: () => {
      globalThis.fetch = realFetch;
    },
  };
}

function aliasesOf(requests: readonly StubRequest[]): string[] {
  const aliases: string[] = [];
  for (const request of requests) {
    if (!request.url.endsWith("/go/exploit/proxy")) continue;
    try {
      const body = JSON.parse(request.body ?? "{}") as Record<string, unknown>;
      aliases.push(String(body["req_alias"] ?? ""));
    } catch {
      aliases.push("");
    }
  }
  return aliases;
}

test("云顶阵容详情与站位并发发起：两个请求都不进 1 秒节流排队", async () => {
  setPlatform("tft");
  const probe = probeThrottle();
  const stub = stubFetch();
  try {
    const [detail, position] = await Promise.all([
      platformCompDetail(PARAMS_KEY, "18.9.1111111"),
      platformCompPosition(PARAMS_KEY),
    ]);
    expect(probe.sleeps).toEqual([]);
    expect(isSupported(detail)).toBe(true);
    if (!isSupported(detail)) return;
    expect(detail.data.name).toBe("古典乐 爵士乐 烬");
    expect(detail.data.heroes.filter((hero) => hero.isCarry).map((hero) => hero.heroName)).toEqual(["烬"]);
    expect(isSupported(position)).toBe(true);
    if (!isSupported(position) || !position.data) return;
    expect(position.data.positions.length).toBe(1);
    expect(position.data.positions[0].heroId).toBe("100593");
    expect(position.data.positions[0].name).toBe("加里奥");
    expect(position.data.finalPositions.length).toBe(2);
    const aliases = aliasesOf(stub.requests);
    expect(aliases.filter((alias) => alias === TFT_ALIAS.allDetail).length).toBe(1);
    expect(aliases.filter((alias) => alias === TFT_ALIAS.position).length).toBe(1);
  } finally {
    stub.restore();
    probe.restore();
  }
});

test("云顶详情与站位的直调同样免排队，其它云顶请求仍按 1 秒排一次队", async () => {
  const probe = probeThrottle();
  const stub = stubFetch();
  try {
    await Promise.all([tftCompDetail(PARAMS_B, undefined, true), tftCompPosition(PARAMS_B, undefined, true)]);
    expect(probe.sleeps).toEqual([]);
    const rows = await tftHeroStats();
    expect(rows.length).toBeGreaterThan(0);
    expect(probe.sleeps.length).toBe(2);
    for (const delay of probe.sleeps) {
      expect(delay).toBeGreaterThan(0);
    }
    expect(Math.max(...probe.sleeps)).toBeGreaterThan(900);
    expect(Math.max(...probe.sleeps)).toBeLessThanOrEqual(1000);
    const aliases = aliasesOf(stub.requests);
    expect(aliases.filter((alias) => alias === TFT_ALIAS.allDetail).length).toBe(1);
    expect(aliases.filter((alias) => alias === TFT_ALIAS.position).length).toBe(1);
    expect(aliases.filter((alias) => alias === TFT_ALIAS.heroRank).length).toBe(1);
  } finally {
    stub.restore();
    probe.restore();
  }
});

test("不带标记的云顶详情与站位仍要排队等待 1 秒节流", async () => {
  const probe = probeThrottle();
  const stub = stubFetch();
  try {
    await Promise.all([tftCompDetail(PARAMS_C), tftCompPosition(PARAMS_C)]);
    const waits = probe.sleeps;
    expect(waits.length).toBeGreaterThan(0);
    expect(waits.length).toBeLessThanOrEqual(2);
    expect(Math.max(...waits)).toBeGreaterThan(900);
    expect(Math.max(...waits)).toBeLessThanOrEqual(1000);
    expect(aliasesOf(stub.requests).filter((alias) => alias === TFT_ALIAS.allDetail).length).toBe(1);
    expect(aliasesOf(stub.requests).filter((alias) => alias === TFT_ALIAS.position).length).toBe(1);
  } finally {
    stub.restore();
    probe.restore();
  }
});

test("金铲铲数据层不经过云顶节流", async () => {
  setPlatform("jcc");
  const probe = probeThrottle();
  const stub = stubFetch();
  try {
    const [heroes, equips] = await Promise.all([fetchStats("hero"), fetchStats("equip")]);
    expect(probe.sleeps).toEqual([]);
    expect(heroes.length).toBeGreaterThan(0);
    expect(equips.length).toBeGreaterThan(0);
    expect(aliasesOf(stub.requests)).toEqual([]);
  } finally {
    stub.restore();
    probe.restore();
  }
});
