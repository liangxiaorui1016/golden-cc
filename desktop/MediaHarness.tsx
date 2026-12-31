/** 视频讲解区测试用入口（仅测试引用，不进入应用页面）。 */
import { mount, View } from "nsh";
import { VideoSection } from "./src/components/VideoSection";

mount(() => (
  <View class="flex-1 bg-background p-6">
    <VideoSection kind="equip" name="石像鬼石板甲" />
  </View>
));
