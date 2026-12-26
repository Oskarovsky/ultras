# Wyjazd

Gra dla pełnoletnich kibiców Ekstraklasy. Chodzisz po mieście, widzisz innych kibiców w okolicy, zakładasz grupę i umawiasz się na prawdziwe mecze.

Pierwsza wersja: iOS, Android i przeglądarka. Sezon 2026/27, 19. kolejka według terminarza Ekstraklasy.

## Serwer

```
cd server
go run .
```

API nasłuchuje na porcie `8787`. Z telefonu w tej samej sieci użyj adresu komputera, na przykład `http://192.168.1.18:8787`.

Miejscowości i współrzędne: GeoNames, licencja CC-BY 4.0. Mapa w przeglądarce: OpenStreetMap.

## Telefon i przeglądarka

```
cd mobile
npm install
npx expo start
```

- Symulator iPhone: `http://127.0.0.1:8787`, potem klawisz `i`.
- Przeglądarka na tym komputerze: klawisz `w`.
- Telefon w tej samej sieci Wi-Fi: otwórz w przeglądarce adres, który pokaże Expo, na przykład `http://192.168.1.18:8081`.

Lokalizacja w przeglądarce telefonu działa na `localhost` albo przez HTTPS. Zwykły adres `http://` w sieci Wi-Fi może zablokować GPS. Wtedy testuj na komputerze albo w aplikacji Expo Go.
