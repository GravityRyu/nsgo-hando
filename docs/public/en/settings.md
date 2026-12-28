---
title: Settings
description: Change the device name, file locations, network, appearance and privacy choices.
group: Use Hando
order: 10
---

Open **Settings** from the sidebar on desktops, the tab bar on phones, or **Settings…** in the **Hando** menu on macOS.

## Identity

**Device name** is the name nearby devices show for this one. **Device type** shows whether Hando presents this device as a desktop or a mobile device.

On Android, tap **Device name**, **Port** or **Receive PIN** to edit it. Tap **Apply** to save or **Cancel** to discard your edits. The settings list shows only whether a PIN is set.

## Folders

On Android, open **Settings** › **Folders** and tap either row to choose a folder in the system picker. The two choices are independent and survive restarts.

- **Choose files from** sets where the file or folder picker opens when you send. You still choose what to send. If the folder becomes unavailable, you can browse from the system default.
- **Save received files to** sets where new files are saved. If Hando loses write access, it declines incoming files until you choose a writable folder or reset the setting.

Tap the reset arrow beside a choice to restore its default. This leaves existing files in place. If Android disables **Use this folder**, try a subfolder such as `Download/Hando`.

## Network

The section opens with the address this device receives on, or why its receiver could not start, with **Retry**.

| Setting | What it does |
| --- | --- |
| Port | The port Hando listens and searches on, 53317 by default. Both devices must use the same one. Press **Apply** after changing it. |
| Encryption | HTTPS encrypts transfers. Turn it off only to work with older setups that use plain HTTP. |
| Receive PIN | Senders must enter this PIN before they can send to you. Leave it empty for none. |

## Receiving

| Setting | What it does |
| --- | --- |
| Quick save | Accepts transfers from [favorites](send-and-receive.md#favorites-and-quick-save) without asking. |
| Save received files to | Choose a destination or select **Use default**. On Android, see [Folders](#folders). |
| Verify checksums | Rejects a file whose SHA-256 does not match what the sender offered. |

## Appearance

Choose light, dark or the system's appearance, and English, Simplified Chinese or the system's language.

On Android 12 and later, Hando uses system colors by default when a palette is available. Turn off **Dynamic color** under **Settings** › **Appearance** to use Hando green. Hando also uses green when the device has no system palette. You can still switch between light and dark under **Theme**.

## Privacy

**Send usage statistics** turns the app's anonymous [usage statistics](privacy.md#usage-statistics) on or off.

## About

Shows the app's version, the LocalSend protocol version and this device's certificate fingerprint, and offers **Check for Updates…**.
