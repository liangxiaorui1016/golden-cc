import { TftError } from "../data/tft";

/** 用户可见的错误摘要：不把上游地址、来源或原始报错直接暴露在界面上。 */
export function errorText(error: unknown): string {
  if (error instanceof TftError && error.result !== null) {
    if (error.result === 101) return "该数据接口暂不可用，请稍后再试。";
    return "数据接口返回异常，请稍后再试。";
  }
  return "请检查网络连接后重试。";
}
