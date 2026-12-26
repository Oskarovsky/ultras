import { Platform } from "react-native";

export function apiBase() {
  if (Platform.OS === "web" && typeof window !== "undefined" && window.location) {
    const host = window.location.hostname;
    if (host === "localhost" || host === "127.0.0.1") return "http://127.0.0.1:8787";
    return window.location.protocol + "//" + host + ":8787";
  }
  return "http://127.0.0.1:8787";
}

export type Club = {
  id: string;
  name: string;
  city: string;
  stadium: string;
  lat: number;
  lng: number;
  color: string;
};

export type Match = {
  id: string;
  round: number;
  kickoff: string;
  home: string;
  away: string;
  city: string;
  stadium: string;
  lat: number;
  lng: number;
};

export type Me = {
  id: number;
  nick: string;
  clubId: string;
  club: string;
  city: string;
  respect: number;
  prestige: number;
  title: string;
  coins: number;
  scarf: string;
  shirt: string;
  looking: string;
  groupId: number | null;
  groupName: string;
};

export type Nearby = {
  id: number;
  nick: string;
  club: string;
  title: string;
  looking: string;
  meters: number;
  sameClub: boolean;
};

export type Group = {
  id: number;
  name: string;
  club: string;
  city: string;
  members: number;
  mine: boolean;
};

export type Item = {
  id: string;
  name: string;
  slot: string;
  price: number;
  prestige: number;
};

export type Shop = {
  id: string;
  clubId: string;
  name: string;
  city: string;
  lat: number;
  lng: number;
};

export type ClubScore = {
  clubId: string;
  club: string;
  city: string;
  fans: number;
  prestige: number;
  trips: number;
  checkins: number;
};

export type MatchRivalry = {
  matchId: string;
  home: string;
  away: string;
  homeFans: number;
  awayFans: number;
  homePrestige: number;
  awayPrestige: number;
  leader: string;
};

export type Mark = {
  id: string;
  name: string;
  kind: string;
  lat: number;
  lng: number;
  clubId: string;
  club: string;
  meters: number;
  mine: boolean;
  canTake: boolean;
};

export type ClubCount = {
  clubId: string;
  club: string;
  count: number;
};

export type Region = {
  id: string;
  name: string;
  kind: string;
  clubId: string;
  club: string;
  groupName: string;
  walkMeters: number;
  walkNeed: number;
  mine: boolean;
  fans: ClubCount[];
  leader: string;
  lead: number;
  notice: string;
};

export type Presence = {
  ok: boolean;
  region: Region | null;
  claimed: boolean;
  me?: Me;
};

export type HeldPlace = {
  id: string;
  name: string;
  kind: string;
  lat: number;
  lng: number;
  club: string;
  clubId: string;
  color: string;
};

export type ClubHeld = {
  clubId: string;
  club: string;
  color: string;
  places: number;
  cities: number;
  claims: number;
};

export type Meet = {
  id: number;
  kind: string;
  status: string;
  from: string;
  to: string;
  incoming: boolean;
};

async function call<T>(path: string, token?: string, body?: unknown): Promise<T> {
  const res = await fetch(apiBase() + path, {
    method: body === undefined ? "GET" : "POST",
    headers: {
      "Content-Type": "application/json",
      ...(token ? { Authorization: "Bearer " + token } : {}),
    },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || "Błąd serwera");
  return data as T;
}

export const api = {
  clubs: () => call<Club[]>("/api/clubs"),
  matches: () => call<Match[]>("/api/matches"),
  register: (nick: string, password: string, clubId: string) =>
    call<{ token: string; me: Me }>("/api/register", undefined, { nick, password, clubId, adult: true }),
  login: (nick: string, password: string) =>
    call<{ token: string; me: Me }>("/api/login", undefined, { nick, password }),
  me: (token: string) => call<Me>("/api/me", token),
  looking: (token: string, looking: string) => call<Me>("/api/looking", token, { looking }),
  presence: (token: string, lat: number, lng: number) => call<Presence>("/api/presence", token, { lat, lng }),
  region: (token: string) => call<Region | null>("/api/region", token),
  nearby: (token: string) => call<Nearby[]>("/api/nearby", token),
  groups: (token: string) => call<Group[]>("/api/groups", token),
  createGroup: (token: string, name: string, city: string) => call<Me>("/api/groups", token, { name, city }),
  joinGroup: (token: string, id: number) => call<Me>(`/api/groups/${id}/join`, token, {}),
  trip: (token: string, id: string) => call(`/api/matches/${id}/trip`, token, {}),
  tripPeople: (token: string, id: string) => call<{ nick: string; club: string }[]>(`/api/matches/${id}/trip`, token),
  checkin: (token: string, id: string) => call<Me>(`/api/matches/${id}/checkin`, token, {}),
  meet: (token: string, userId: number, kind: string) => call("/api/meet", token, { userId, kind }),
  meets: (token: string) => call<Meet[]>("/api/meets", token),
  accept: (token: string, id: number) => call(`/api/meets/${id}/accept`, token, {}),
  shops: (token: string) => call<Shop[]>("/api/shops", token),
  items: () => call<Item[]>("/api/items"),
  bag: (token: string) => call<Item[]>("/api/bag", token),
  buy: (token: string, shopId: string, itemId: string) => call<Me>(`/api/shops/${shopId}/buy`, token, { itemId }),
  wear: (token: string, itemId: string) => call<Me>("/api/wear", token, { itemId }),
  rivalry: (token: string) => call<{ clubs: ClubScore[]; matches: MatchRivalry[]; mine: string }>("/api/rivalry", token),
  marks: (token: string) => call<Mark[]>("/api/marks", token),
  claimMark: (token: string, id: string) => call<Me>(`/api/marks/${encodeURIComponent(id)}/claim`, token, {}),
  expansion: (token: string) => call<{ placesTotal: number; held: HeldPlace[]; clubs: ClubHeld[]; mine: string }>("/api/expansion", token),
};
