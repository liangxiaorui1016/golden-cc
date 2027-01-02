import { mount, View } from "nsh";
import { CompDetail } from "./src/pages/CompDetail";

mount(() => (
  <View class="flex-1 bg-background">
    <CompDetail compId="910" gameVersion="19.2d" title="九场阵容" />
  </View>
));
