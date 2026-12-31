/** 测试夹具壳：在 App 引擎内直接调用 fetchCompRank 验证缓存、并发合并与 force 语义。 */
import { mount, signal, Text, View } from "nsh";
import { Button } from "nsh/base";
import { fetchCompRank } from "./src/data/dataj";

export function ArtworkHarness() {
  const status = signal("就绪");
  const count = signal(0);

  const runConcurrent = async () => {
    const [a, b] = await Promise.all([fetchCompRank(), fetchCompRank()]);
    count.set(a.comps.length + b.comps.length);
    status.set("并发完成");
  };
  const runCached = async () => {
    const result = await fetchCompRank();
    count.set(result.comps.length);
    status.set("缓存完成");
  };
  const runForce = async () => {
    const result = await fetchCompRank(undefined, undefined, true);
    count.set(result.comps.length);
    status.set("强制完成");
  };

  return (
    <View class="flex-1 flex-col items-center justify-center gap-3">
      <Text>{status()}</Text>
      <Text>{`数量 ${count()}`}</Text>
      <Button onPress={() => void runConcurrent()}>并发请求</Button>
      <Button onPress={() => void runCached()}>缓存读取</Button>
      <Button onPress={() => void runForce()}>强制刷新</Button>
    </View>
  );
}

mount(() => <ArtworkHarness />);
