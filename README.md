# Pocket OBS

**Control OBS Studio from your phone without leaving your game.** Switch scenes, adjust audio levels and save the last two minutes of gameplay right from your mobile browser.

Pocket OBS runs on your Windows PC. Connect your phone to the same home network and scan the QR code on your PC. No mobile app or Pocket OBS account is required.

**[Download Pocket OBS for Windows x64](https://github.com/nnik2170-stack/pocket-obs/releases/download/v0.6.0/PocketOBS_Windows_0.6.0.zip)** · [Release notes](https://github.com/nnik2170-stack/pocket-obs/releases/tag/v0.6.0)

Extract `PocketOBS_Windows_0.6.0.zip` and run the installer. If you download from the release page, choose this ZIP under **Assets**. The **Source code** archives are for building the app yourself.

<p align="center">
  <img src="docs/scenes-en.png" width="320" alt="Pocket OBS on a phone showing a live preview, stream controls and four scenes with Break selected">
</p>

<p align="center"><em>Pocket OBS with sample data.</em></p>

## What you can do from your phone

| Feature | Controls |
| --- | --- |
| Stream | Preview the live scene, check elapsed time and confirm before starting or ending a stream. |
| Scenes | Switch between scenes set up in OBS. |
| Audio | Adjust game, Discord and microphone levels independently, mute sources and monitor audio meters. |
| Clips | Start the replay buffer and save recent gameplay to your PC. |
| Twitch | Read chat, check your viewer count and update the stream title. |
| DonationAlerts | View recent donations and messages. |
| Stream notes | Save a stream outline and timestamps on your PC. Connected devices can see your notes. Pocket OBS keeps them off Twitch. |

## Interface language

Use the menu at the top of the panel to choose English, Russian, German, Simplified Chinese or Japanese. English is the default. Each browser remembers your choice for the current panel address, so your phone and PC can use different languages.

## First-time setup

1. Install [OBS Studio](https://obsproject.com/) 28 or later on a Windows x64 PC. Connect your PC and phone to the same trusted home network. Your PC can use Ethernet.
2. Extract the release ZIP, run `PocketOBS_Setup_0.6.0.exe` and confirm the installation. The installer is unsigned. You can verify the ZIP against the SHA-256 checksum in the release notes.
3. Open **Start → Pocket OBS**. If your browser does not open automatically, open the [desktop panel](http://localhost:17891/#phone) on the same PC.
4. Start OBS. If WebSocket is disabled, close OBS, click **Enable WebSocket** in the desktop panel and restart OBS. To connect manually, open **Audio sources & connection** and enter your OBS WebSocket port and password.
5. Scan the QR code in the **Phone** section with your phone’s camera and open the link. To pair manually, open the address shown under **Phone** in your mobile browser and enter the code displayed on your PC.
6. Before going live, switch scenes from your phone and check that the scene changes in OBS.

> **Keep your pairing code private.** Anyone on your network with the pairing link can control your stream. The mobile panel uses HTTP on your local network. Do not expose port 17892 to the internet. Keep the QR code off stream. If viewers see it, click **Change code** on your PC and pair your phone again.

## Configuration

### Audio

In OBS, add separate application audio capture sources for your game and Discord. On your PC, open **Audio → Sources** in Pocket OBS. Assign three different sources to Game, Discord and Microphone, then click **Save**. If you hear an echo in a recording, check whether Desktop Audio is also capturing the game or Discord.

<p align="center"><img src="docs/mixer-en.png" width="340" alt="Audio mixer with separate volume controls for the game, Discord and microphone"></p>

The sliders adjust audio levels in OBS. Use Windows to adjust your headphone volume separately.

### Clips

Before going live, click **Set up clips · 120 s** on your PC and restart OBS. On your phone, tap **Start buffer**. Wait two minutes, tap **Clip · 2 min** and check the saved file on your PC. Clip length depends on how long the buffer has been running and how much memory is available.

### Start Pocket OBS with OBS Studio

In OBS, open **Tools → Scripts → +**. Paste the following path into the file picker’s address bar, press Enter and select `PocketOBS.lua`.

```text
%APPDATA%\Microsoft\Windows\Start Menu\Programs\Pocket OBS
```

The desktop panel will open with the QR code each time you start OBS. The server keeps running after you close OBS. To shut it down, click **Stop server** in the desktop panel settings.

### Twitch and DonationAlerts

Sign in to the services you want to use under **Services** on your PC. You can control scenes, audio and clips without signing in. Before updating your stream title, check the channel name in **Stream settings**. Choose your streaming destination in OBS Studio.

## Troubleshooting

| Problem | What to check |
| --- | --- |
| Your phone cannot reach your PC | Check that both devices are on the same network. Guest Wi-Fi or a VPN may isolate them. Allow Pocket OBS through the Windows firewall on your trusted private network. Restart the server after changing networks. |
| The QR code will not scan | Enter the 16-character code from your PC or paste the pairing link. You can also tap **QR from photo** to select a saved image. Your phone’s browser processes the image locally. |
| Pocket OBS cannot connect to OBS Studio | Check that WebSocket is enabled and verify the port and password. For a portable OBS installation, use manual setup. |
| Buttons do not vibrate | Check **Button feedback** at the bottom of the mobile panel. Haptic feedback depends on your device, browser and system settings. |
| The installer says the port is in use | Click **Stop server** in the previous version’s desktop panel. Closing the browser tab leaves the server running. |

## Updating and uninstalling

**To update**, close OBS, stop the Pocket OBS server and run the new installer. Your settings are preserved. Refresh the page on your phone.

**To uninstall**, remove the script from OBS, stop the server and delete the Pocket OBS installation folder from the Start menu directory shown above. Pocket OBS stores settings and history separately in `%APPDATA%\PocketOBS`. Delete that folder only if you also want to clear your settings and history.

## Development

[Build and test](docs/BUILD.md) · [Changelog](CHANGELOG.md) · [Third-party licenses](LICENSES.txt)

When reporting a bug, include your Pocket OBS version, phone operating system, browser and steps to reproduce the issue. Hide QR codes, pairing links, passwords, chat messages and donation details in screenshots.

Pocket OBS is an independent project. OBS Studio, Twitch, Discord and DonationAlerts belong to their respective owners.
