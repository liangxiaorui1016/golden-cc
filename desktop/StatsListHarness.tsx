import { mount, View } from "nsh";
import { StatsPage } from "./src/pages/StatsPage";

mount(() => (
  <View class="h-full w-full flex-col bg-background">
    <StatsPage kind="trait" />
  </View>
));
