/** 视频讲解组件测试用入口（仅测试引用，不进入应用页面）。 */
import { mount, View } from "nsh";
import { VideoButton } from "./src/components/VideoButton";

mount(() => (
  <View class="flex-1 gap-3 bg-background p-6">
    <VideoButton kind="equip" name="石像鬼石板甲" />
    <VideoButton kind="trait" name="主唱" />
    <VideoButton
      kind="equip"
      name="测试视频"
      target={{
        mode: "video",
        url: "https://game.gtimg.cn/demo.mp4",
        title: "测试视频",
        source: "测试",
      }}
    />
    <VideoButton
      kind="hex"
      name="测试网页"
      target={{
        mode: "webview",
        url: "https://example.com/",
        title: "测试网页",
        source: "测试",
      }}
    />
  </View>
));
