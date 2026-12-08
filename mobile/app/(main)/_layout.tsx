import { Stack } from "expo-router";
import { useEffect } from "react";
import { Platform, StyleSheet, useWindowDimensions, View } from "react-native";
import Animated, { Easing, useAnimatedStyle, useSharedValue, withTiming } from "react-native-reanimated";
import { CompactWidthView } from "../../modules/lorca-core/CompactWidthView";
import { t, useLanguage } from "../../src/i18n";
import { PaneWidth, useSidebarCollapsed, useSidebarWidth, useWide } from "../../src/ui/layout";
import { useStackScreenOptions } from "../../src/ui/navigation";
import { Sidebar } from "../../src/ui/Sidebar";
import { usePalette } from "../../src/ui/theme";

// A chat opened from a link or a notification still has the list under it.
export const unstable_settings = { initialRouteName: "(tabs)" };

/// The tabs and the open chat. A narrow window stacks the chat over the tabs. A wide one keeps
/// the list in a sidebar that can fold away, and this stack is the pane beside it: its first
/// screen is the empty pane (the tabs with their bar hidden) and a chat takes the place of the
/// one before it.
export default function MainLayout() {
  useLanguage();
  const p = usePalette();
  const wide = useWide();
  const sidebarWidth = useSidebarWidth();
  const sidebarCollapsed = useSidebarCollapsed();
  const sidebarOpen = wide && !sidebarCollapsed;
  const { width } = useWindowDimensions();
  const screenOptions = useStackScreenOptions();

  // Track the folded state rather than `wide`, so widening a window shows the sidebar at once
  // while toggling it slides the column smoothly off the left edge.
  const sidebarProgress = useSharedValue(sidebarCollapsed ? 0 : 1);
  const sidebarTargetWidth = useSharedValue(sidebarWidth);
  useEffect(() => {
    sidebarTargetWidth.value = sidebarWidth;
  }, [sidebarWidth, sidebarTargetWidth]);
  useEffect(() => {
    sidebarProgress.value = withTiming(sidebarCollapsed ? 0 : 1, { duration: 240, easing: Easing.out(Easing.cubic) });
  }, [sidebarCollapsed, sidebarProgress]);
  const sidebarAnimatedStyle = useAnimatedStyle(() => ({
    width: sidebarProgress.value * sidebarTargetWidth.value,
  }));

  return (
    <View style={[styles.panes, { backgroundColor: p.background }]}>
      {wide ? (
        <Animated.View
          style={[styles.sidebarSlot, sidebarAnimatedStyle]}
          pointerEvents={sidebarOpen ? "auto" : "none"}
          accessibilityElementsHidden={!sidebarOpen}
          importantForAccessibility={sidebarOpen ? "auto" : "no-hide-descendants"}
        >
          {/* Compact, as a split view's sidebar column is: the list's bar keeps its phone arrangement. */}
          <CompactWidthView style={[styles.sidebar, { width: sidebarWidth, borderRightColor: p.separator }]}>
            <Sidebar />
          </CompactWidthView>
        </Animated.View>
      ) : null}
      <View style={styles.pane}>
        <PaneWidth value={sidebarOpen ? width - sidebarWidth : width}>
          <Stack screenOptions={screenOptions}>
            <Stack.Screen name="(tabs)" options={{ title: t("Chats"), headerShown: false }} />
            <Stack.Screen
              name="chat/[id]"
              options={{
                ...(Platform.OS === "android" ? { headerShown: false } : { headerTransparent: true, headerShadowVisible: false, headerTitleAlign: "center" as const }),
                // Beside the sidebar there is nothing to go back to.
                ...(wide ? { headerBackVisible: false, gestureEnabled: false, animation: "none" as const } : null),
              }}
            />
          </Stack>
        </PaneWidth>
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  panes: { flex: 1, flexDirection: "row" },
  sidebarSlot: { overflow: "hidden", alignItems: "flex-end" },
  sidebar: { flex: 1, borderRightWidth: StyleSheet.hairlineWidth },
  pane: { flex: 1 },
});
