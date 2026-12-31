import { mount, View } from "nsh";
import { StatsDetail } from "./src/components/StatsDetail";
import { hexRows } from "./test-fixtures";

mount(() => (
  <View class="flex-1 bg-background">
    <StatsDetail kind="hex" row={hexRows[0]} season={null} onBack={() => {}} />
  </View>
));
