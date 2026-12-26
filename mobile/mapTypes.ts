export type MapPin = {
  id: string;
  lat: number;
  lng: number;
  title: string;
  description: string;
  color: string;
};

export type CityMapProps = {
  lat: number;
  lng: number;
  latitudeDelta: number;
  longitudeDelta: number;
  pins: MapPin[];
  style?: object;
  showsUser?: boolean;
};
