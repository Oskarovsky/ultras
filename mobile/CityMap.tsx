import MapView, { Marker } from "react-native-maps";
import { CityMapProps } from "./mapTypes";

export function CityMap({ lat, lng, latitudeDelta, longitudeDelta, pins, style, showsUser }: CityMapProps) {
  return (
    <MapView
      style={style}
      region={{ latitude: lat, longitude: lng, latitudeDelta, longitudeDelta }}
      showsUserLocation={showsUser}
    >
      {pins.map((pin) => (
        <Marker
          key={pin.id}
          coordinate={{ latitude: pin.lat, longitude: pin.lng }}
          title={pin.title}
          description={pin.description}
          pinColor={pin.color}
        />
      ))}
    </MapView>
  );
}
