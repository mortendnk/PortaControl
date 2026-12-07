# PortaControl for Android

Kotlin + Jetpack Compose, minSdk 26, compileSdk/targetSdk 36, JDK 17+. The app only talks to the
PortaControl server, never directly to the air conditioner (the unit accepts only one connection).

- **Pairing**: scan the QR code from web UI › Settings › Access, find the server via mDNS
  (`_portacontrol._tcp`), or enter address + API key. Links of the form `portacontrol://connect?url=…&key=…`
  work as well.
- **Live**: Server-Sent Events while the app is visible.
- **Widget** and **Quick Settings tile** control the favourite unit (set in the app's settings).
- Push notifications while the app is closed go through ntfy (set up in the web UI).
- Language: English by default (`res/values/`), German in `res/values-de/`.

```bash
./gradlew testDebugUnitTest assembleDebug     # app/build/outputs/apk/debug/
./gradlew assembleRelease                     # signed with android/keystore.properties, otherwise the debug key
```
