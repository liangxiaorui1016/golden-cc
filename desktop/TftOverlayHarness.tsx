import { mount, View } from "nsh";
import { loadFavorites } from "./src/favorites";
import { OverlayContent } from "./src/components/overlay/OverlayContent";
import { overlayWidth, overlayStyle, setOverlayStyle } from "./src/overlay";
import { setPlatform } from "./src/store";

setPlatform("tft");
setOverlayStyle("panel");
void loadFavorites();

mount(() => (
  <View class="h-full w-full flex-col bg-background">
    <View class="h-10 flex-none" />
    <View class="min-h-0 min-w-0 flex-1 flex-row">
      <View class="w-52 flex-none" />
      <View class="min-h-0 min-w-0 flex-1 flex-col">
        <View
          testID="overlay-host"
          class="flex-none"
          style={{ width: overlayWidth(overlayStyle()) }}
        >
          <OverlayContent />
        </View>
      </View>
    </View>
  </View>
));
