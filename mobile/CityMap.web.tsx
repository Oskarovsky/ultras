import { useMemo } from "react";
import { Image, StyleSheet, Text, View } from "react-native";
import { CityMapProps } from "./mapTypes";

const TILE = 256;

function project(lat: number, lng: number, zoom: number) {
  const scale = TILE * 2 ** zoom;
  const x = ((lng + 180) / 360) * scale;
  const sin = Math.sin((lat * Math.PI) / 180);
  const y = (0.5 - Math.log((1 + sin) / (1 - sin)) / (4 * Math.PI)) * scale;
  return { x, y };
}

function zoomFor(latitudeDelta: number) {
  const zoom = Math.round(Math.log2(360 / Math.max(latitudeDelta, 0.01)));
  return Math.max(5, Math.min(16, zoom));
}

export function CityMap({ lat, lng, latitudeDelta, pins, style }: CityMapProps) {
  const zoom = zoomFor(latitudeDelta);
  const center = project(lat, lng, zoom);
  const tiles = useMemo(() => {
    const originX = Math.floor(center.x / TILE) - 2;
    const originY = Math.floor(center.y / TILE) - 2;
    const next = [];
    for (let y = originY; y <= originY + 4; y++) {
      for (let x = originX; x <= originX + 4; x++) {
        const max = 2 ** zoom;
        const tileX = ((x % max) + max) % max;
        if (y < 0 || y >= max) continue;
        next.push({
          key: `${zoom}-${tileX}-${y}`,
          uri: `https://tile.openstreetmap.org/${zoom}/${tileX}/${y}.png`,
          left: x * TILE - center.x,
          top: y * TILE - center.y,
        });
      }
    }
    return next;
  }, [center.x, center.y, zoom]);

  return (
    <View style={[styles.map, style]}>
      {tiles.map((tile) => (
        <Image
          key={tile.key}
          source={{ uri: tile.uri }}
          style={[styles.tile, { left: "50%", top: "50%", marginLeft: tile.left, marginTop: tile.top }]}
        />
      ))}
      {pins.map((pin) => {
        const point = project(pin.lat, pin.lng, zoom);
        return (
          <View
            key={pin.id}
            style={[styles.pin, { left: "50%", top: "50%", marginLeft: point.x - center.x - 7, marginTop: point.y - center.y - 7, backgroundColor: pin.color }]}
          />
        );
      })}
      <View style={styles.here} />
      <Text style={styles.credit}>© OpenStreetMap</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  map: { overflow: "hidden", backgroundColor: "#d9e2d3" },
  tile: { position: "absolute", width: TILE, height: TILE },
  pin: { position: "absolute", width: 14, height: 14, borderRadius: 7, borderWidth: 2, borderColor: "#fff" },
  here: { position: "absolute", left: "50%", top: "50%", width: 12, height: 12, marginLeft: -6, marginTop: -6, borderRadius: 6, backgroundColor: "#1d4ed8", borderWidth: 2, borderColor: "#fff" },
  credit: { position: "absolute", right: 6, bottom: 4, fontSize: 10, color: "#333", backgroundColor: "rgba(255,255,255,0.75)", paddingHorizontal: 4 },
});
