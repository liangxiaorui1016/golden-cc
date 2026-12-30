/** 用户可见的错误摘要：不把上游地址、来源或原始报错直接暴露在界面上。 */
export function errorText(_error: unknown): string {
  return "请检查网络连接后重试。";
}
