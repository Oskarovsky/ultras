import { useEffect, useMemo, useState } from "react";
import {
  ActivityIndicator,
  Pressable,
  SafeAreaView,
  ScrollView,
  StyleSheet,
  Text,
  TextInput,
  View,
} from "react-native";
import AsyncStorage from "@react-native-async-storage/async-storage";
import * as Location from "expo-location";
import { StatusBar } from "expo-status-bar";
import { CityMap } from "./CityMap";
import { api, Club, ClubHeld, ClubScore, Group, HeldPlace, Item, Mark, Match, MatchRivalry, Me, Meet, Nearby, Region, Shop } from "./api";

type Tab = "miasto" | "mecze" | "liga" | "sklep" | "grupa" | "ja";

export default function App() {
  const [ready, setReady] = useState(false);
  const [adult, setAdult] = useState(false);
  const [token, setToken] = useState("");
  const [me, setMe] = useState<Me | null>(null);
  const [clubs, setClubs] = useState<Club[]>([]);
  const [tab, setTab] = useState<Tab>("miasto");
  const [error, setError] = useState("");

  useEffect(() => {
    (async () => {
      try {
        setClubs(await api.clubs());
        const saved = await AsyncStorage.getItem("wyjazd-token");
        if (saved) {
          setToken(saved);
          setMe(await api.me(saved));
          setAdult(true);
        }
      } catch (err) {
        setError(err instanceof Error ? err.message : "Brak połączenia z serwerem");
      } finally {
        setReady(true);
      }
    })();
  }, []);

  async function enter(nextToken: string, nextMe: Me) {
    await AsyncStorage.setItem("wyjazd-token", nextToken);
    setToken(nextToken);
    setMe(nextMe);
    setError("");
  }

  if (!ready) {
    return (
      <View style={styles.center}>
        <ActivityIndicator />
      </View>
    );
  }

  if (!adult) {
    return (
      <SafeAreaView style={styles.screen}>
        <Text style={styles.kicker}>WYJAZD</Text>
        <Text style={styles.title}>Gra dla pełnoletnich kibiców</Text>
        <Text style={styles.body}>
          Chodzisz po mieście, szukasz swoich, zakładasz grupę i jedziesz na prawdziwy mecz Ekstraklasy.
          Lokalizacja działa tylko wtedy, gdy aplikacja jest otwarta.
        </Text>
        {error ? <Text style={styles.error}>{error}</Text> : null}
        <Pressable style={styles.primary} onPress={() => setAdult(true)}>
          <Text style={styles.primaryText}>Mam ukończone 18 lat</Text>
        </Pressable>
      </SafeAreaView>
    );
  }

  if (!me) {
    return <Auth clubs={clubs} onEnter={enter} />;
  }

  return (
    <SafeAreaView style={styles.screen}>
      <StatusBar style="dark" />
      <View style={styles.top}>
        <View>
          <Text style={styles.kicker}>{me.club}</Text>
          <Text style={styles.nick}>{me.nick}</Text>
        </View>
        <Text style={styles.badge}>{me.title} · {me.prestige} · {me.coins} zł</Text>
      </View>
      <View style={styles.bodyFlex}>
        {tab === "miasto" ? <City token={token} me={me} clubs={clubs} onMe={setMe} /> : null}
        {tab === "mecze" ? <Matches token={token} me={me} onMe={setMe} /> : null}
        {tab === "liga" ? <League token={token} me={me} /> : null}
        {tab === "sklep" ? <Shops token={token} me={me} onMe={setMe} /> : null}
        {tab === "grupa" ? <Groups token={token} me={me} onMe={setMe} /> : null}
        {tab === "ja" ? <Profile token={token} me={me} onMe={setMe} onLogout={async () => {
          await AsyncStorage.removeItem("wyjazd-token");
          setMe(null);
          setToken("");
        }} /> : null}
      </View>
      <View style={styles.tabs}>
        {(["miasto", "mecze", "liga", "sklep", "grupa", "ja"] as Tab[]).map((id) => (
          <Pressable key={id} onPress={() => setTab(id)} style={styles.tab}>
            <Text style={[styles.tabText, tab === id && styles.tabOn]}>{id}</Text>
          </Pressable>
        ))}
      </View>
    </SafeAreaView>
  );
}

function Auth({ clubs, onEnter }: { clubs: Club[]; onEnter: (token: string, me: Me) => void }) {
  const [nick, setNick] = useState("");
  const [password, setPassword] = useState("");
  const [clubId, setClubId] = useState(clubs[0]?.id || "");
  const [mode, setMode] = useState<"register" | "login">("register");
  const [error, setError] = useState("");

  async function submit() {
    try {
      const res = mode === "register" ? await api.register(nick, password, clubId) : await api.login(nick, password);
      onEnter(res.token, res.me);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Nie udało się wejść");
    }
  }

  return (
    <SafeAreaView style={styles.screen}>
      <ScrollView contentContainerStyle={styles.pad}>
        <Text style={styles.kicker}>WYJAZD</Text>
        <Text style={styles.title}>{mode === "register" ? "Wybierz klub" : "Wróć do gry"}</Text>
        <TextInput style={styles.input} placeholder="Nick" autoCapitalize="none" value={nick} onChangeText={setNick} />
        <TextInput style={styles.input} placeholder="Hasło" secureTextEntry value={password} onChangeText={setPassword} />
        {mode === "register" ? clubs.map((club) => (
          <Pressable key={club.id} onPress={() => setClubId(club.id)} style={[styles.club, clubId === club.id && styles.clubOn]}>
            <View style={[styles.dot, { backgroundColor: club.color }]} />
            <Text style={styles.clubName}>{club.name}</Text>
            <Text style={styles.muted}>{club.city}</Text>
          </Pressable>
        )) : null}
        {error ? <Text style={styles.error}>{error}</Text> : null}
        <Pressable style={styles.primary} onPress={submit}>
          <Text style={styles.primaryText}>{mode === "register" ? "Zaczynam" : "Loguję się"}</Text>
        </Pressable>
        <Pressable onPress={() => setMode(mode === "register" ? "login" : "register")}>
          <Text style={styles.link}>{mode === "register" ? "Mam już konto" : "Zakładam konto"}</Text>
        </Pressable>
      </ScrollView>
    </SafeAreaView>
  );
}

function City({ token, me, clubs, onMe }: { token: string; me: Me; clubs: Club[]; onMe: (me: Me) => void }) {
  const [here, setHere] = useState<{ lat: number; lng: number } | null>(null);
  const [nearby, setNearby] = useState<Nearby[]>([]);
  const [marks, setMarks] = useState<Mark[]>([]);
  const [area, setArea] = useState<Region | null>(null);
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");
  const home = useMemo(() => clubs.find((club) => club.id === me.clubId), [clubs, me.clubId]);

  useEffect(() => {
    let alive = true;
    let watch: Location.LocationSubscription | undefined;
    const tick = async (lat: number, lng: number) => {
      if (!alive) return;
      const next = { lat, lng };
      setHere(next);
      const ping = await api.presence(token, next.lat, next.lng);
      if (!alive) return;
      setArea(ping.region);
      if (ping.region?.notice) setNotice(ping.region.notice);
      if (ping.claimed && ping.me) onMe(ping.me);
      setNearby(await api.nearby(token));
      setMarks(await api.marks(token));
    };
    (async () => {
      const perm = await Location.requestForegroundPermissionsAsync();
      if (perm.status !== "granted") {
        setError("Bez lokalizacji nie da się szukać ludzi w mieście.");
        return;
      }
      try {
        const pos = await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Balanced });
        await tick(pos.coords.latitude, pos.coords.longitude);
        watch = await Location.watchPositionAsync(
          { accuracy: Location.Accuracy.Balanced, distanceInterval: 12, timeInterval: 4000 },
          (next) => { tick(next.coords.latitude, next.coords.longitude).catch((err) => setError(String(err.message || err))); },
        );
      } catch (err) {
        setError(err instanceof Error ? err.message : "Nie mam pozycji");
      }
    })();
    return () => {
      alive = false;
      watch?.remove();
    };
  }, [token]);

  const region = here || (home ? { lat: home.lat, lng: home.lng } : { lat: 52.23, lng: 21.01 });

  return (
    <View style={styles.bodyFlex}>
      <CityMap
        style={styles.map}
        lat={region.lat}
        lng={region.lng}
        latitudeDelta={0.04}
        longitudeDelta={0.04}
        showsUser
        pins={[
          ...clubs.map((club) => ({
            id: "club-" + club.id,
            lat: club.lat,
            lng: club.lng,
            title: club.stadium,
            description: club.name,
            color: club.id === me.clubId ? club.color : "#666",
          })),
          ...marks.map((mark) => ({
            id: "mark-" + mark.id,
            lat: mark.lat,
            lng: mark.lng,
            title: mark.name,
            description: (mark.club || "Wolne miejsce") + " · znak tylko w grze",
            color: mark.mine ? "#1f4d3a" : mark.clubId ? "#9b2c2c" : "#c4a574",
          })),
        ]}
      />
      <ScrollView style={styles.sheet}>
        {notice ? (
          <View style={styles.notice}>
            <Text style={styles.noticeText}>{notice}</Text>
            <Pressable onPress={() => setNotice("")}><Text style={styles.noticeClose}>Zamknij</Text></Pressable>
          </View>
        ) : null}
        <Text style={styles.section}>Rejon</Text>
        <Text style={styles.muted}>Gdy wejdziesz w rejon, aplikacja da znać, że teren można zająć. Przejdź ten rejon, a teren przejmie twój klub. Widać też, ilu kibiców którego klubu jest tu teraz.</Text>
        {area ? (
          <View style={styles.card}>
            <Text style={styles.clubName}>{area.name}</Text>
            <Text style={styles.muted}>{area.club ? "Zajęty przez " + area.club + (area.groupName ? " · " + area.groupName : "") : "Teren wolny"}</Text>
            <Text style={styles.muted}>{area.mine ? "Ten teren jest twojego klubu." : "Przejście rejonu: " + area.walkMeters + " z " + area.walkNeed + " m"}</Text>
            <Text style={styles.muted}>{advantageText(area)}</Text>
            {area.fans.map((fan) => (
              <Text key={fan.clubId} style={styles.muted}>{fan.club}: {fan.count}</Text>
            ))}
          </View>
        ) : (
          <Text style={styles.body}>Tu nie ma rejonu do zajęcia.</Text>
        )}
        <Text style={styles.section}>Znaki klubu</Text>
        <Text style={styles.muted}>W dużym mieście jest jeden znak klubu i o niego walczą kibice. Mniejsze miejscowości też mają po jednym znaku. Wszystko zostaje tylko w aplikacji.</Text>
        {marks.slice(0, 8).map((mark) => (
          <View key={mark.id} style={styles.card}>
            <Text style={styles.clubName}>{mark.name}</Text>
            <Text style={styles.muted}>{mark.kind} · {mark.club || "wolne"} · około {mark.meters} m</Text>
            <Text style={styles.muted}>{mark.mine ? "Tu już jest znak twojego klubu." : mark.meters <= 50 ? "Wejdź w rejon i przejdź go, żeby zająć teren." : "Podejdź do tego rejonu."}</Text>
          </View>
        ))}
        <Text style={styles.section}>W okolicy</Text>
        <Text style={styles.muted}>Widać tylko osoby z otwartą aplikacją. Odległość jest zaokrąglona, bez dokładnego punktu.</Text>
        {error ? <Text style={styles.error}>{error}</Text> : null}
        {nearby.length === 0 ? <Text style={styles.body}>Nikogo teraz nie ma w promieniu 2,5 km.</Text> : null}
        {nearby.map((person) => (
          <View key={person.id} style={styles.card}>
            <Text style={styles.clubName}>{person.nick} · {person.title}</Text>
            <Text style={styles.muted}>{person.club} · około {person.meters} m · {person.sameClub ? "swój klub" : "inny klub"}</Text>
            <View style={styles.row}>
              <Pressable style={styles.small} onPress={() => api.meet(token, person.id, "meet").catch((err) => setError(err.message))}>
                <Text>Zaproś na spotkanie</Text>
              </Pressable>
              {me.looking === "partner" && person.looking === "partner" ? (
                <Pressable style={styles.small} onPress={() => api.meet(token, person.id, "partner").catch((err) => setError(err.message))}>
                  <Text>Podobne kibicowanie</Text>
                </Pressable>
              ) : null}
            </View>
          </View>
        ))}
      </ScrollView>
    </View>
  );
}

function Matches({ token, me, onMe }: { token: string; me: Me; onMe: (me: Me) => void }) {
  const [matches, setMatches] = useState<Match[]>([]);
  const [open, setOpen] = useState("");
  const [people, setPeople] = useState<{ nick: string; club: string }[]>([]);
  const [error, setError] = useState("");

  useEffect(() => {
    api.matches().then(setMatches).catch((err) => setError(err.message));
  }, []);

  return (
    <ScrollView contentContainerStyle={styles.pad}>
      <Text style={styles.title}>19. kolejka</Text>
      <Text style={styles.muted}>Godziny i miasta są z prawdziwego terminarza Ekstraklasy 2026/27.</Text>
      {error ? <Text style={styles.error}>{error}</Text> : null}
      {matches.map((match) => (
        <View key={match.id} style={styles.card}>
          <Text style={styles.clubName}>{match.home} – {match.away}</Text>
          <Text style={styles.muted}>{formatKick(match.kickoff)} · {match.stadium}, {match.city}</Text>
          <View style={styles.row}>
            <Pressable style={styles.small} onPress={async () => {
              try {
                await api.trip(token, match.id);
                onMe(await api.me(token));
                setOpen(match.id);
                setPeople(await api.tripPeople(token, match.id));
              } catch (err) {
                setError(err instanceof Error ? err.message : "Błąd");
              }
            }}>
              <Text>Jadę</Text>
            </Pressable>
            <Pressable style={styles.small} onPress={async () => {
              setOpen(match.id);
              setPeople(await api.tripPeople(token, match.id));
            }}>
              <Text>Kto jedzie</Text>
            </Pressable>
            <Pressable style={styles.small} onPress={async () => {
              try {
                onMe(await api.checkin(token, match.id));
                setError("");
              } catch (err) {
                setError(err instanceof Error ? err.message : "Błąd");
              }
            }}>
              <Text>Melduję się</Text>
            </Pressable>
          </View>
          {open === match.id ? (
            <Text style={styles.body}>{people.length ? people.map((p) => p.nick + " (" + p.club + ")").join(", ") : "Na razie nikt się nie zapisał."}</Text>
          ) : null}
        </View>
      ))}
      <Text style={styles.muted}>Twój klub: {me.club}. Meldunek liczy się przy stadionie w dniu meczu.</Text>
    </ScrollView>
  );
}

function Groups({ token, me, onMe }: { token: string; me: Me; onMe: (me: Me) => void }) {
  const [groups, setGroups] = useState<Group[]>([]);
  const [name, setName] = useState("");
  const [city, setCity] = useState(me.city);
  const [error, setError] = useState("");

  async function reload() {
    setGroups(await api.groups(token));
  }

  useEffect(() => {
    reload().catch((err) => setError(err.message));
  }, [token]);

  return (
    <ScrollView contentContainerStyle={styles.pad}>
      <Text style={styles.title}>Grupa</Text>
      <Text style={styles.body}>{me.groupName ? "Jesteś w grupie " + me.groupName : "Nie należysz jeszcze do żadnej grupy."}</Text>
      {!me.groupId ? (
        <View style={styles.card}>
          <TextInput style={styles.input} placeholder="Nazwa grupy" value={name} onChangeText={setName} />
          <TextInput style={styles.input} placeholder="Miasto" value={city} onChangeText={setCity} />
          <Pressable style={styles.primary} onPress={async () => {
            try {
              onMe(await api.createGroup(token, name, city));
              await reload();
            } catch (err) {
              setError(err instanceof Error ? err.message : "Błąd");
            }
          }}>
            <Text style={styles.primaryText}>Zakładam grupę</Text>
          </Pressable>
        </View>
      ) : null}
      {error ? <Text style={styles.error}>{error}</Text> : null}
      {groups.map((group) => (
        <View key={group.id} style={styles.card}>
          <Text style={styles.clubName}>{group.name}</Text>
          <Text style={styles.muted}>{group.club} · {group.city} · {group.members} os.</Text>
          {!me.groupId && group.club === me.club ? (
            <Pressable style={styles.small} onPress={async () => {
              try {
                onMe(await api.joinGroup(token, group.id));
                await reload();
              } catch (err) {
                setError(err instanceof Error ? err.message : "Błąd");
              }
            }}>
              <Text>Dołączam</Text>
            </Pressable>
          ) : null}
        </View>
      ))}
    </ScrollView>
  );
}

function League({ token, me }: { token: string; me: Me }) {
  const [clubs, setClubs] = useState<ClubScore[]>([]);
  const [matches, setMatches] = useState<MatchRivalry[]>([]);
  const [held, setHeld] = useState<HeldPlace[]>([]);
  const [expansion, setExpansion] = useState<ClubHeld[]>([]);
  const [placesTotal, setPlacesTotal] = useState(0);
  const [error, setError] = useState("");

  useEffect(() => {
    Promise.all([api.rivalry(token), api.expansion(token)]).then(([rivalry, map]) => {
      setClubs(rivalry.clubs);
      setMatches(rivalry.matches);
      setHeld(map.held);
      setExpansion(map.clubs);
      setPlacesTotal(map.placesTotal);
    }).catch((err) => setError(err.message));
  }, [token, me.prestige]);

  return (
    <ScrollView contentContainerStyle={styles.pad}>
      <Text style={styles.title}>Rywalizacja</Text>
      <Text style={styles.body}>Kluby walczą prestiżem kibiców, zapisami na wyjazd i meldunkami przy stadionie. Twój klub: {me.club}.</Text>
      {error ? <Text style={styles.error}>{error}</Text> : null}
      <Text style={styles.section}>Ekspansja w Polsce</Text>
      <Text style={styles.muted}>Zajęte miejscowości: {held.length} z {placesTotal}. Kolor znaku pokazuje, który klub jest tam najmocniejszy.</Text>
      <CityMap
        style={styles.poland}
        lat={52.1}
        lng={19.4}
        latitudeDelta={6.2}
        longitudeDelta={6.2}
        pins={held.map((place) => ({
          id: place.id,
          lat: place.lat,
          lng: place.lng,
          title: place.name,
          description: place.club,
          color: place.color,
        }))}
      />
      {expansion.filter((club) => club.places > 0).map((club, index) => (
        <View key={club.clubId} style={[styles.card, club.club === me.club && styles.clubOn]}>
          <Text style={styles.clubName}>{index + 1}. {club.club}</Text>
          <Text style={styles.muted}>miejscowości {club.places} · miasta {club.cities} · znaki {club.claims}</Text>
        </View>
      ))}
      {held.slice(0, 12).map((place) => (
        <Text key={place.id} style={styles.muted}>{place.name} · {place.club}</Text>
      ))}
      <Text style={styles.section}>Tabela klubów</Text>
      {clubs.map((club, index) => (
        <View key={club.clubId} style={[styles.card, club.club === me.club && styles.clubOn]}>
          <Text style={styles.clubName}>{index + 1}. {club.club}</Text>
          <Text style={styles.muted}>{club.city} · prestiż {club.prestige} · kibice {club.fans} · wyjazdy {club.trips} · meldunki {club.checkins}</Text>
        </View>
      ))}
      <Text style={styles.section}>Kto jedzie na mecz</Text>
      {matches.map((match) => (
        <View key={match.matchId} style={styles.card}>
          <Text style={styles.clubName}>{match.home} – {match.away}</Text>
          <Text style={styles.muted}>{match.home}: {match.homeFans} os., prestiż {match.homePrestige}</Text>
          <Text style={styles.muted}>{match.away}: {match.awayFans} os., prestiż {match.awayPrestige}</Text>
          <Text style={styles.body}>Prowadzi: {match.leader}</Text>
        </View>
      ))}
    </ScrollView>
  );
}

function Shops({ token, me, onMe }: { token: string; me: Me; onMe: (me: Me) => void }) {
  const [shops, setShops] = useState<Shop[]>([]);
  const [items, setItems] = useState<Item[]>([]);
  const [bag, setBag] = useState<Item[]>([]);
  const [shopId, setShopId] = useState("");
  const [error, setError] = useState("");

  async function reload() {
    const [nextShops, nextItems, nextBag] = await Promise.all([api.shops(token), api.items(), api.bag(token)]);
    setShops(nextShops);
    setItems(nextItems);
    setBag(nextBag);
    if (!shopId && nextShops.length) {
      const home = nextShops.find((shop) => shop.clubId === me.clubId) || nextShops[0];
      setShopId(home.id);
    }
  }

  useEffect(() => {
    reload().catch((err) => setError(err.message));
  }, [token]);

  const owned = new Set(bag.map((item) => item.id));

  return (
    <ScrollView contentContainerStyle={styles.pad}>
      <Text style={styles.title}>Sklepy</Text>
      <Text style={styles.body}>Masz {me.coins} zł. Droższy szalik albo koszulka daje większy prestiż. Zakup działa tylko przy sklepie, z włączoną pozycją.</Text>
      {error ? <Text style={styles.error}>{error}</Text> : null}
      {shops.map((shop) => (
        <Pressable key={shop.id} style={[styles.club, shopId === shop.id && styles.clubOn]} onPress={() => setShopId(shop.id)}>
          <Text style={styles.clubName}>{shop.name}</Text>
          <Text style={styles.muted}>{shop.city}</Text>
        </Pressable>
      ))}
      <Text style={styles.section}>Towar</Text>
      {items.map((item) => (
        <View key={item.id} style={styles.card}>
          <Text style={styles.clubName}>{item.name}</Text>
          <Text style={styles.muted}>{item.price} zł · prestiż {item.prestige}</Text>
          {owned.has(item.id) ? (
            <Pressable style={styles.small} onPress={async () => {
              try {
                onMe(await api.wear(token, item.id));
                setError("");
              } catch (err) {
                setError(err instanceof Error ? err.message : "Błąd");
              }
            }}>
              <Text>{me.scarf === item.id || me.shirt === item.id ? "Założone" : "Załóż"}</Text>
            </Pressable>
          ) : (
            <Pressable style={styles.small} onPress={async () => {
              try {
                onMe(await api.buy(token, shopId, item.id));
                await reload();
                setError("");
              } catch (err) {
                setError(err instanceof Error ? err.message : "Błąd");
              }
            }}>
              <Text>Kup tutaj</Text>
            </Pressable>
          )}
        </View>
      ))}
    </ScrollView>
  );
}

function Profile({ token, me, onMe, onLogout }: { token: string; me: Me; onMe: (me: Me) => void; onLogout: () => void }) {
  const [meets, setMeets] = useState<Meet[]>([]);
  const [error, setError] = useState("");

  async function reload() {
    setMeets(await api.meets(token));
  }

  useEffect(() => {
    reload().catch((err) => setError(err.message));
  }, [token]);

  return (
    <ScrollView contentContainerStyle={styles.pad}>
      <Text style={styles.title}>{me.nick}</Text>
      <Text style={styles.body}>{me.club} · {me.title} · prestiż {me.prestige} · {me.coins} zł</Text>
      <Text style={styles.muted}>Szalik: {me.scarf || "brak"} · koszulka: {me.shirt || "brak"}</Text>
      <Text style={styles.section}>Czego szukasz</Text>
      {[
        ["none", "Tylko gram"],
        ["company", "Szukam ekipy na miasto i mecz"],
        ["partner", "Szukam kogoś o podobnym kibicowaniu"],
      ].map(([id, label]) => (
        <Pressable key={id} style={[styles.club, me.looking === id && styles.clubOn]} onPress={async () => {
          onMe(await api.looking(token, id));
        }}>
          <Text>{label}</Text>
        </Pressable>
      ))}
      <Text style={styles.section}>Zaproszenia</Text>
      {error ? <Text style={styles.error}>{error}</Text> : null}
      {meets.length === 0 ? <Text style={styles.muted}>Nie ma jeszcze zaproszeń.</Text> : null}
      {meets.map((meet) => (
        <View key={meet.id} style={styles.card}>
          <Text>{meet.from} → {meet.to}</Text>
          <Text style={styles.muted}>{meet.kind === "partner" ? "podobne kibicowanie" : "spotkanie"} · {meet.status}</Text>
          {meet.incoming ? (
            <Pressable style={styles.small} onPress={async () => {
              await api.accept(token, meet.id);
              onMe(await api.me(token));
              await reload();
            }}>
              <Text>Przyjmuję</Text>
            </Pressable>
          ) : null}
        </View>
      ))}
      <Pressable onPress={onLogout}><Text style={styles.link}>Wyloguj</Text></Pressable>
    </ScrollView>
  );
}

function advantageText(area: Region) {
  if (!area.leader) return "Nie ma tu teraz kibiców.";
  if (area.leader === "remis") return "Teraz jest remis.";
  if (area.fans.length < 2) return "Na miejscu jest " + area.leader + ".";
  return "Przewaga: " + area.leader + " o " + area.lead;
}

function formatKick(value: string) {
  const date = new Date(value);
  return date.toLocaleString("pl-PL", { weekday: "short", day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" });
}

const styles = StyleSheet.create({
  screen: { flex: 1, backgroundColor: "#f4f1ea" },
  center: { flex: 1, alignItems: "center", justifyContent: "center" },
  pad: { padding: 20, gap: 10 },
  bodyFlex: { flex: 1 },
  kicker: { color: "#1f4d3a", fontWeight: "700", letterSpacing: 1, marginBottom: 6 },
  title: { fontSize: 28, fontWeight: "700", color: "#1c1915", marginBottom: 8 },
  nick: { fontSize: 22, fontWeight: "700", color: "#1c1915" },
  body: { fontSize: 16, lineHeight: 22, color: "#2a261f", marginBottom: 8 },
  muted: { color: "#5e584e", marginBottom: 6 },
  error: { color: "#9b2c2c", marginVertical: 8 },
  primary: { backgroundColor: "#1f4d3a", borderRadius: 14, padding: 14, alignItems: "center", marginTop: 8 },
  primaryText: { color: "#f7f3ea", fontWeight: "700" },
  link: { color: "#1f4d3a", marginTop: 14, fontWeight: "600" },
  input: { backgroundColor: "#fff", borderRadius: 12, padding: 12, borderWidth: 1, borderColor: "#e2d9cb", marginBottom: 8 },
  club: { flexDirection: "row", alignItems: "center", gap: 8, backgroundColor: "#fff", padding: 12, borderRadius: 12, marginBottom: 6 },
  clubOn: { borderWidth: 2, borderColor: "#1f4d3a" },
  clubName: { fontWeight: "700", color: "#1c1915", flex: 1 },
  dot: { width: 12, height: 12, borderRadius: 6 },
  top: { paddingHorizontal: 16, paddingVertical: 10, flexDirection: "row", justifyContent: "space-between", alignItems: "center" },
  badge: { backgroundColor: "#e7efe9", color: "#1f4d3a", overflow: "hidden", paddingHorizontal: 10, paddingVertical: 6, borderRadius: 999, fontWeight: "700" },
  tabs: { flexDirection: "row", borderTopWidth: 1, borderColor: "#e2d9cb", backgroundColor: "#fffdf8" },
  tab: { flex: 1, paddingVertical: 14, alignItems: "center" },
  tabText: { textTransform: "capitalize", color: "#5e584e", fontWeight: "600" },
  tabOn: { color: "#1f4d3a" },
  map: { height: 280 },
  poland: { height: 260, borderRadius: 14, marginBottom: 10 },
  sheet: { flex: 1, padding: 16 },
  section: { fontSize: 18, fontWeight: "700", marginTop: 8, marginBottom: 6 },
  card: { backgroundColor: "#fff", borderRadius: 14, padding: 12, marginBottom: 8, borderWidth: 1, borderColor: "#e2d9cb" },
  row: { flexDirection: "row", flexWrap: "wrap", gap: 8, marginTop: 8 },
  small: { backgroundColor: "#e7efe9", borderRadius: 10, paddingHorizontal: 10, paddingVertical: 8 },
  notice: { backgroundColor: "#1f4d3a", borderRadius: 14, padding: 12, marginBottom: 10 },
  noticeText: { color: "#f7f3ea", fontWeight: "700", fontSize: 16 },
  noticeClose: { color: "#f7f3ea", marginTop: 8, fontWeight: "600" },
});
